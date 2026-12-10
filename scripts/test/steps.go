package main

import (
	"context"
	"os"
	"os/exec"
	"strings"
	"time"
)

type state int

const (
	waiting state = iota
	running
	passed
	failed
)

// step is a check that runs before the tests.
type step struct {
	name  string
	args  []string
	state state
	took  time.Duration
	out   string
	// silent steps fail by printing something, as gofmt -l does.
	silent bool
}

func (s *step) run(ctx context.Context) bool {
	began := time.Now()
	out, err := exec.CommandContext(ctx, s.args[0], s.args[1:]...).CombinedOutput()
	s.out, s.took = string(out), time.Since(began)
	if err != nil && s.out == "" {
		s.out = err.Error()
	}
	return err == nil && (!s.silent || strings.TrimSpace(s.out) == "")
}

func npm(name, script string) *step {
	return &step{name: name, args: []string{"npm", "run", "--silent", script}}
}

func fullSteps() []*step {
	return []*step{
		{name: "Go format", args: []string{"gofmt", "-l", "."}, silent: true},
		{name: "Go vet", args: []string{"go", "vet", "./..."}},
		npm("Frontend lint", "check"), npm("TypeScript", "types:check"), npm("Frontend build", "build"),
	}
}

// assetSteps builds the frontend when page tests would find neither the built
// assets nor the dev server's.
func assetSteps() []*step {
	if missing("public/build/manifest.json") && missing("public/hot") {
		return []*step{npm("Frontend build", "build")}
	}
	return nil
}

func missing(file string) bool {
	_, err := os.Stat(file)
	return err != nil
}
