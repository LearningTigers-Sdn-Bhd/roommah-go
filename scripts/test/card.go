package main

import (
	"fmt"
	"os"
	"slices"
	"strings"
)

const (
	cardWidth    = 62
	shownFails   = 5
	linesPerFail = 12
)

// printCard sums the run up, with the first failures.
func (r *run) printCard() {
	done, bad, tests := r.count()
	color, headline := green, `\(^o^)/  ALL ROOMS READY`
	if r.failed() {
		color, headline = red, "( >_<)   DO NOT DISTURB: something failed"
	}
	rows := []string{bold(headline), ""}
	row := func(label, value string) { rows = append(rows, dim(pad(label, 9))+value) }
	if len(r.rooms) > 0 {
		value := fmt.Sprintf("%d passed", tests-r.failedTests())
		if n := r.failedTests(); n > 0 {
			value += ", " + red(fmt.Sprintf("%d failed", n))
		}
		row("Tests", value)
		value = fmt.Sprintf("%d of %d checked", done, r.total)
		if bad > 0 {
			value += ", " + red(fmt.Sprintf("%d need work", bad))
		}
		if n := r.cached(); n > 0 {
			value += dim(fmt.Sprintf(" (%d cached)", n))
		}
		row("Rooms", value)
	}
	if name, took := r.slowest(); took > 1 {
		row("Slowest", fmt.Sprintf("%s %s", name, dim(fmt.Sprintf("%.1fs", took))))
	}
	row("Time", fmt.Sprintf("%.1fs", r.took.Seconds()))

	fmt.Println("  " + color("╭"+strings.Repeat("─", cardWidth)+"╮"))
	for _, text := range rows {
		fmt.Println("  " + color("│") + "  " + pad(text, cardWidth-2) + color("│"))
	}
	fmt.Println("  " + color("╰"+strings.Repeat("─", cardWidth)+"╯"))
	fmt.Println()
	switch {
	case !r.failed():
	case os.Getenv("CI") != "":
		r.printFullOutput() // Nobody can ask for more there.
	default:
		r.printFailures(shownFails, linesPerFail)
	}
}

func (r *run) printFullOutput() { r.printFailures(1<<30, 1<<30) }

func (r *run) printFailures(most, lines int) {
	shown := 0
	show := func(title string, out []string, hint string) {
		if shown++; shown > most {
			return
		}
		fmt.Println("  " + red("✗ "+title))
		for _, line := range out {
			fmt.Println("    " + line)
		}
		if hint != "" {
			fmt.Println("    " + sky(hint))
		}
		fmt.Println()
	}
	for _, s := range r.steps {
		if s.state == failed {
			show(s.name, last(clean(s.out), lines), "Run it alone: "+clip(strings.Join(s.args, " "), 60))
		}
	}
	if out := r.build.String(); r.testsErr != nil && strings.TrimSpace(out) != "" {
		show("Compiling the tests", first(clean(out), lines), "")
	}
	for _, room := range r.rooms {
		for _, f := range room.failures {
			out := first(clean(f.out), lines)
			if len(out) == 0 && len(room.failures) > 1 {
				continue // Its subtest says what went wrong.
			}
			hint := "Run it alone: laravel test " + room.name
			if f.test != "" {
				top, _, _ := strings.Cut(f.test, "/")
				hint += " --run " + top
			}
			show(strings.TrimSpace(room.name+"  "+f.test), out, hint)
		}
	}
	if shown > most {
		fmt.Println("  " + dim(fmt.Sprintf("and %d more", shown-most)) + "\n")
	}
	if shown == 0 && r.testsErr != nil {
		fmt.Println("  " + red("✗ go test: "+r.testsErr.Error()) + "\n")
	}
}

// clean drops the lines go test adds around a test's own output.
func clean(out string) []string {
	var lines []string
	for line := range strings.Lines(out) {
		line = strings.TrimRight(line, "\r\n")
		if trimmed := strings.TrimSpace(line); trimmed == "" || strings.HasPrefix(trimmed, "=== ") || strings.HasPrefix(trimmed, "--- ") {
			continue
		}
		lines = append(lines, line)
	}
	return lines
}

func first(lines []string, most int) []string {
	if len(lines) > most {
		return append(slices.Clone(lines[:most]), dim("..."))
	}
	return lines
}

func last(lines []string, most int) []string {
	if len(lines) > most {
		return append([]string{dim("...")}, lines[len(lines)-most:]...)
	}
	return lines
}

func (r *run) failedTests() int {
	n := 0
	for _, room := range r.rooms {
		for _, f := range room.failures {
			if f.test != "" && !strings.Contains(f.test, "/") {
				n++
			}
		}
	}
	return n
}

func (r *run) cached() int {
	n := 0
	for _, room := range r.rooms {
		if room.cached {
			n++
		}
	}
	return n
}

func (r *run) slowest() (name string, took float64) {
	for _, room := range r.rooms {
		if room.took > took && !room.cached {
			name, took = room.name, room.took
		}
	}
	return name, took
}
