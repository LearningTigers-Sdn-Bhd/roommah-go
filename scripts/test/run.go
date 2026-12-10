package main

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"os/exec"
	"path"
	"strings"
	"sync"
	"time"
)

// room is a test package.
type room struct {
	pkg, name string
	state     state
	test      string // The test that started last.
	tests     int
	took      float64
	cached    bool
	failures  []failure
	out       map[string]*strings.Builder // By test; "" is the package itself.
}

type failure struct{ test, out string }

// run is one pass over a plan.
type run struct {
	plan
	mu       sync.Mutex
	rooms    []*room
	began    time.Time
	took     time.Duration
	testing  bool
	build    strings.Builder // Compiler output, and anything else that is not a test's.
	testsErr error
}

func newRun(work plan) *run {
	r := &run{plan: work, began: time.Now()}
	for _, pkg := range work.packages {
		r.rooms = append(r.rooms, &room{pkg: pkg, name: path.Base(pkg), out: map[string]*strings.Builder{}})
	}
	for _, s := range work.steps {
		s.state, s.out, s.took = waiting, "", 0
	}
	return r
}

func (r *run) start(ctx context.Context) {
	show := newScreen(r)
	show.open()
	defer show.close()
	defer func() { r.locked(func() { r.took = time.Since(r.began) }) }()

	for _, s := range r.steps {
		r.locked(func() { s.state = running })
		next := *s
		ok := next.run(ctx)
		next.state = failed
		if ok {
			next.state = passed
		}
		r.locked(func() { *s = next })
		if !ok {
			return
		}
	}
	if len(r.rooms) > 0 {
		r.locked(func() { r.testing = true })
		err := r.runTests(ctx)
		r.locked(func() { r.testing, r.testsErr = false, err })
	}
}

func (r *run) locked(change func()) {
	r.mu.Lock()
	defer r.mu.Unlock()
	change()
}

func (r *run) runTests(ctx context.Context) error {
	args := []string{"test", "-json", "-p", "4"}
	if r.pattern != "" {
		args = append(args, "-run", r.pattern)
	}
	if r.skip != "" {
		args = append(args, "-skip", r.skip)
	}
	for _, room := range r.rooms {
		args = append(args, "./"+room.pkg)
	}
	cmd := exec.CommandContext(ctx, "go", args...)
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	stdout, err := cmd.StdoutPipe()
	if err != nil {
		return err
	}
	if err := cmd.Start(); err != nil {
		return err
	}
	// Not a Scanner: one line of test output can be longer than its limit.
	lines := bufio.NewReader(stdout)
	for {
		line, err := lines.ReadBytes('\n')
		var e event
		if json.Unmarshal(line, &e) == nil {
			r.locked(func() { r.record(e) })
		} else if len(line) > 0 {
			r.build.Write(line)
		}
		if errors.Is(err, io.EOF) {
			break
		} else if err != nil {
			return errors.Join(err, cmd.Wait())
		}
	}
	err = cmd.Wait()
	r.build.Write(stderr.Bytes())
	return err
}

// event is a line of `go test -json`.
type event struct {
	Action, Package, Test, Output string
	Elapsed                       float64
}

func (r *run) record(e event) {
	if e.Action == "build-output" {
		r.build.WriteString(e.Output)
		return
	}
	room := r.room(e.Package)
	if room == nil {
		return
	}
	top := e.Test != "" && !strings.Contains(e.Test, "/")
	switch e.Action {
	case "start":
		room.state = running
	case "run":
		if top {
			room.test = e.Test
		}
	case "output":
		if room.out[e.Test] == nil {
			room.out[e.Test] = &strings.Builder{}
		}
		room.out[e.Test].WriteString(e.Output)
		room.cached = room.cached || e.Test == "" && strings.Contains(e.Output, "(cached)")
	case "pass", "skip", "fail":
		if e.Test == "" {
			room.finish(e)
			return
		}
		if top && e.Action != "skip" {
			room.tests++
		}
		if e.Action == "fail" {
			room.failures = append(room.failures, failure{e.Test, room.output(e.Test)})
		}
		delete(room.out, e.Test)
	}
}

func (r *run) room(pkg string) *room {
	for _, room := range r.rooms {
		if "app/"+room.pkg == pkg {
			return room
		}
	}
	return nil
}

func (room *room) finish(e event) {
	room.state, room.took = passed, e.Elapsed
	if e.Action != "fail" {
		return
	}
	room.state = failed
	if len(room.failures) > 0 {
		return
	}
	// No test failed by itself: the package crashed, or did not compile.
	var out strings.Builder
	for test := range room.out {
		out.WriteString(room.output(test))
	}
	room.failures = []failure{{"", out.String()}}
}

func (room *room) output(test string) string {
	if room.out[test] == nil {
		return ""
	}
	return room.out[test].String()
}

func (r *run) failed() bool {
	if r.testsErr != nil {
		return true
	}
	for _, s := range r.steps {
		if s.state == failed {
			return true
		}
	}
	return false
}

// retry plans another run of only the failed tests, or of everything again when a
// check stopped the run before the tests.
func (r *run) retry() plan {
	again := r.plan
	again.title = "knocking again"
	var packages []string
	for _, room := range r.rooms {
		if room.state == failed {
			packages = append(packages, room.pkg)
		}
	}
	if len(packages) > 0 {
		again.steps, again.packages = nil, packages
	}
	return again
}

// count returns how many rooms are done and how many failed, and the tests run.
func (r *run) count() (done, bad, tests int) {
	for _, room := range r.rooms {
		tests += room.tests
		if room.state >= passed {
			done++
		}
		if room.state == failed {
			bad++
		}
	}
	return done, bad, tests
}
