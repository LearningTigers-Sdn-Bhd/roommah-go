// Package heavylock lets one heavy command run at a time across every Roommah
// checkout and worktree on this machine. Others wait.
package heavylock

import (
	"fmt"
	"net"
	"os"
	"time"
)

// The lock is a listening local port: the OS frees it when the process ends, even
// if it is killed, so a stale lock cannot block anyone.
const address = "127.0.0.1:28417"

// held keeps the listener reachable: the garbage collector closes a lost one.
var held net.Listener

// Wait blocks until this process holds the lock, which it keeps until it exits.
// Commands it starts inherit the lock through the environment.
func Wait() {
	if os.Getenv("GOFLAGS") == "" {
		os.Setenv("GOFLAGS", "-p=4") // Leave cores for the desktop.
	}
	if os.Getenv("ROOMMAH_HEAVY") != "" {
		return
	}
	for waited := false; ; waited = true {
		if lock, err := net.Listen("tcp", address); err == nil {
			held = lock
			os.Setenv("ROOMMAH_HEAVY", "1")
			return
		} else if !waited {
			fmt.Fprintf(os.Stderr, "Waiting for another heavy command to finish (%v)\n", err)
		}
		time.Sleep(time.Second)
	}
}
