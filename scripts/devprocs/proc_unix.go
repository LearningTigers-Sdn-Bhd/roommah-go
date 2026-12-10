//go:build !windows

package main

import (
	"os"
	"os/exec"
	"syscall"
)

// detach gives the child its own process group, so a signal sent to this
// launcher's group reaches the child only once, through terminate.
func detach(c *exec.Cmd) { c.SysProcAttr = &syscall.SysProcAttr{Setpgid: true} }

func terminate(p *os.Process) { _ = p.Signal(syscall.SIGTERM) }
