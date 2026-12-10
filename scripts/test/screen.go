package main

import (
	"fmt"
	"os"
	"strings"
	"sync"
	"time"
)

const (
	roomsPerFloor = 6
	hotelWidth    = 30
	streetWidth   = 60
)

var chores = []string{
	"Fluffing the pillows", "Counting the towels", "Checking under the beds", "Polishing the door handles",
	"Straightening the minibar", "Chasing the last sock", "Tasting the breakfast", "Tipping the bellhop",
}

// screen draws the run as a hotel at night: each test package is a room, and its
// window lights up when its tests pass. Off a terminal it prints plain lines.
//
// shortcut: it needs a terminal at least 74 columns wide, measure it if that bites.
type screen struct {
	run   *run
	live  bool
	lines int // Height of the last frame, to draw the next one over it.
	tick  int
	told  map[string]bool
	stop  chan struct{}
	done  sync.WaitGroup
}

func newScreen(r *run) *screen {
	return &screen{run: r, live: onTerminal(os.Stdout), told: map[string]bool{}, stop: make(chan struct{})}
}

func (s *screen) open() {
	if s.live {
		enableColors()
		fmt.Print("\x1b[?25l") // Hide the cursor.
	}
	s.draw()
	s.done.Go(func() {
		ticker := time.NewTicker(120 * time.Millisecond)
		defer ticker.Stop()
		for {
			select {
			case <-s.stop:
				return
			case <-ticker.C:
				s.tick++
				s.draw()
			}
		}
	})
}

func (s *screen) close() {
	close(s.stop)
	s.done.Wait()
	s.draw()
	if s.live {
		fmt.Print("\x1b[?25h")
	}
}

func (s *screen) draw() {
	s.run.mu.Lock()
	defer s.run.mu.Unlock()
	if !s.live {
		s.tell()
		return
	}
	frame := s.frame()
	var out strings.Builder
	if s.lines > 0 {
		fmt.Fprintf(&out, "\x1b[%dA", s.lines)
	}
	for _, line := range frame {
		out.WriteString("\x1b[2K" + line + "\n")
	}
	// Rooms that checked out leave fewer lines than the last frame had.
	if extra := s.lines - len(frame); extra > 0 {
		out.WriteString(strings.Repeat("\x1b[2K\n", extra) + fmt.Sprintf("\x1b[%dA", extra))
	}
	s.lines = len(frame)
	fmt.Print(out.String())
}

// tell prints each finished step and package once, for logs and CI.
func (s *screen) tell() {
	say := func(name string, state state, detail string) {
		if state < passed || s.told[name] {
			return
		}
		s.told[name] = true
		mark := "PASS"
		if state == failed {
			mark = "FAIL"
		}
		fmt.Printf("%s  %-28s %s\n", mark, name, detail)
	}
	for _, step := range s.run.steps {
		say(step.name, step.state, fmt.Sprintf("%.1fs", step.took.Seconds()))
	}
	for _, room := range s.run.rooms {
		say(room.pkg, room.state, fmt.Sprintf("%d tests  %.1fs", room.tests, room.took))
	}
}

func (s *screen) frame() []string {
	took := s.run.took
	if took == 0 {
		took = time.Since(s.run.began)
	}
	clock := fmt.Sprintf("%d:%02d", int(took.Minutes()), int(took.Seconds())%60)
	lines := []string{"", "  " + pad(violet("roommah")+dim(" ~ ")+bold("laravel test")+"  "+dim(s.run.title), streetWidth+3) + dim(clock), ""}

	hotel, desk := s.hotel(), s.desk()
	for i := range max(len(hotel), len(desk)) {
		left, right := "", ""
		if i < len(hotel) {
			left = hotel[i]
		}
		if i < len(desk) {
			right = desk[i]
		}
		lines = append(lines, "  "+pad(left, hotelWidth)+right)
	}
	return append(append(lines, s.street()...), "")
}

// hotel draws the building, with the first room on the top floor.
func (s *screen) hotel() []string {
	if len(s.run.rooms) == 0 {
		return nil
	}
	inside := roomsPerFloor*3 + 1
	wall := night("█")
	lines := []string{
		"      " + amber("★ ★ ★ ★ ★"),
		"  " + night(strings.Repeat("▄", inside+2)),
	}
	floors := (len(s.run.rooms) + roomsPerFloor - 1) / roomsPerFloor
	for floor := range floors {
		row := " "
		for i := floor * roomsPerFloor; i < (floor+1)*roomsPerFloor; i++ {
			window := "  "
			if i < len(s.run.rooms) {
				window = s.window(s.run.rooms[i].state, i)
			}
			row += window + " "
		}
		lines = append(lines, dim(fmt.Sprintf("%d ", floors-floor))+wall+row+wall)
	}
	door := "▐▌"
	half := (inside - 2) / 2
	return append(lines, "  "+wall+strings.Repeat(" ", half)+violet(door)+strings.Repeat(" ", inside-2-half)+wall)
}

func (s *screen) window(state state, room int) string {
	switch state {
	case passed:
		return amber("▄▄")
	case failed:
		return red("XX")
	case running:
		if (s.tick/3+room)%2 == 0 {
			return orange("▄▀")
		}
		return amber("▀▄")
	}
	return night("▄▄")
}

// desk lists the checks, then the tests in progress.
func (s *screen) desk() []string {
	lines := []string{dim("FRONT DESK")}
	for _, step := range s.run.steps {
		took := ""
		if step.state >= passed {
			took = dim(fmt.Sprintf("%.1fs", step.took.Seconds()))
		}
		lines = append(lines, s.mark(step.state)+" "+pad(step.name, 20)+took)
	}
	if len(s.run.rooms) == 0 {
		return lines
	}
	done, bad, _ := s.run.count()
	state := waiting
	switch {
	case bad > 0:
		state = failed
	case done == len(s.run.rooms):
		state = passed
	case s.run.testing:
		state = running
	}
	lines = append(lines, s.mark(state)+" "+pad("Tests", 20)+dim(fmt.Sprintf("%d/%d rooms", done, len(s.run.rooms))))
	for _, room := range s.run.rooms {
		if room.state == running && len(lines) < 11 {
			lines = append(lines, "  "+sky(pad(clip(room.name, 13), 13))+" "+dim(clip(room.test, 26)))
		}
	}
	return lines
}

func (s *screen) mark(state state) string {
	switch state {
	case passed:
		return green("✓")
	case failed:
		return red("✗")
	case running:
		return sky(string([]rune("⠋⠙⠹⠸⠼⠴⠦⠧⠇⠏")[s.tick%10]))
	}
	return dim("·")
}

// street shows the bellhop, who reaches the flag when everything is done.
func (s *screen) street() []string {
	done, bad, tests := s.run.count()
	total := len(s.run.rooms) + len(s.run.steps)
	for _, step := range s.run.steps {
		if step.state >= passed {
			done++
		}
		if step.state == failed {
			bad++
		}
	}
	bellhop, note := []string{"( ^_^)o", "( ^_^)/"}[s.tick/3%2], chores[s.tick/20%len(chores)]+"..."
	finished := s.run.took > 0
	switch {
	case bad > 0:
		bellhop, note = "( >_<) ", "Someone left a mess in there."
	case finished && done == total:
		bellhop, note = `\(^o^)/`, "Every light is on."
	case s.run.testing && tests == 0 && !finished:
		note = "Making the beds (compiling the tests)..."
	}
	room := streetWidth - len([]rune(bellhop))
	at := room * done / max(total, 1)
	return []string{
		"  " + night(strings.Repeat("▔", streetWidth+5)),
		"  " + amber(strings.Repeat("·", at)) + bold(bellhop) + night(strings.Repeat("·", room-at)) + " " + green("|▶"),
		"",
		"  " + pad(violet(note), 46) + dim(fmt.Sprintf("%d tests", tests)),
	}
}
