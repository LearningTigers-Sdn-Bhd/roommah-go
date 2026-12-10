//go:build windows

package main

import (
	"os"
	"os/exec"
)

func detach(*exec.Cmd) {}

// Windows has no SIGTERM, so a stop is a kill, as in the framework's own
// process runner.
func terminate(p *os.Process) { _ = p.Kill() }
