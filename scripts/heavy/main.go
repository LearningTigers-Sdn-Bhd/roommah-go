// Command heavy runs one heavy command (go test, go build, npm run build, vp check)
// at a time across every Roommah checkout and worktree on this machine.
//
// Usage: go run ./scripts/heavy go test -p 2 ./tests/feature/ledger
package main

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
	"os/signal"
	"runtime"

	"app/scripts/heavylock"
)

func main() {
	args := os.Args[1:]
	if len(args) == 0 {
		fmt.Fprintln(os.Stderr, "usage: go run ./scripts/heavy <command> [args]")
		os.Exit(2)
	}
	heavylock.Wait()

	// Run at low priority where the OS has nice.
	if runtime.GOOS != "windows" {
		args = append([]string{"nice", "-n", "10"}, args...)
	}
	// Ctrl+C reaches the command too; stay alive to hold the lock until it ends.
	signal.Notify(make(chan os.Signal, 1), os.Interrupt)

	cmd := exec.Command(args[0], args[1:]...)
	cmd.Stdin, cmd.Stdout, cmd.Stderr = os.Stdin, os.Stdout, os.Stderr
	err := cmd.Run()
	if err == nil {
		return
	}
	var exit *exec.ExitError
	if errors.As(err, &exit) && exit.ExitCode() > 0 {
		os.Exit(exit.ExitCode())
	}
	fmt.Fprintln(os.Stderr, "heavy:", err)
	os.Exit(1)
}
