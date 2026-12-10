//go:build windows

package main

import (
	"os"
	"syscall"
)

// enableColors asks older Windows consoles to understand colors and cursor moves.
func enableColors() {
	const virtualTerminal = 0x0004
	var mode uint32
	handle := syscall.Handle(os.Stdout.Fd())
	if syscall.GetConsoleMode(handle, &mode) == nil {
		set := syscall.NewLazyDLL("kernel32.dll").NewProc("SetConsoleMode")
		_, _, _ = set.Call(uintptr(handle), uintptr(mode|virtualTerminal))
	}
}
