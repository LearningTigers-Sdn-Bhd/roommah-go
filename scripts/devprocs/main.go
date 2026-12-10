// Command devprocs runs the web server and the queue worker from one built
// binary, so air compiles the app once per change instead of once per process.
// It replaces a shell script so the dev server also starts on Windows.
//
// Usage: devprocs <path-to-app-binary>
package main

import (
	"fmt"
	"os"
	"os/exec"
	"os/signal"
	"sync"
	"syscall"
)

func main() {
	if len(os.Args) != 2 {
		fmt.Fprintln(os.Stderr, "usage: devprocs <app-binary>")
		os.Exit(2)
	}
	bin := os.Args[1]

	procs := []*exec.Cmd{command(bin), command(bin, "queue:work")}
	for _, p := range procs {
		if err := p.Start(); err != nil {
			fmt.Fprintln(os.Stderr, "devprocs:", err)
			stopAll(procs)
			os.Exit(1)
		}
	}

	signals := make(chan os.Signal, 1)
	signal.Notify(signals, os.Interrupt, syscall.SIGTERM)
	go func() {
		<-signals
		stopAll(procs)
	}()

	var wg sync.WaitGroup
	for _, p := range procs {
		wg.Add(1)
		go func() {
			defer wg.Done()
			_ = p.Wait()
		}()
	}
	wg.Wait()
}

func command(bin string, args ...string) *exec.Cmd {
	c := exec.Command(bin, args...)
	c.Stdout, c.Stderr = os.Stdout, os.Stderr
	detach(c)
	return c
}

// stopAll sends each running child one graceful stop, so the framework can
// finish in-flight work. A second signal would make it stop at once.
func stopAll(procs []*exec.Cmd) {
	for _, p := range procs {
		if p.Process != nil {
			terminate(p.Process)
		}
	}
}
