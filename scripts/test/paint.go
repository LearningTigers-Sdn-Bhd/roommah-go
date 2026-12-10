package main

import (
	"os"
	"strings"
	"unicode/utf8"
)

var plain = os.Getenv("NO_COLOR") != "" || !onTerminal(os.Stdout)

func paint(code string) func(string) string {
	return func(text string) string {
		if plain || text == "" {
			return text
		}
		return "\x1b[" + code + "m" + text + "\x1b[0m"
	}
}

var (
	bold   = paint("1")
	dim    = paint("38;2;107;114;128")
	night  = paint("38;2;55;65;95")
	amber  = paint("38;2;251;191;36")
	orange = paint("38;2;180;110;30")
	green  = paint("38;2;74;222;128")
	red    = paint("38;2;248;113;113")
	violet = paint("38;2;167;139;250")
	sky    = paint("38;2;125;211;252")
)

func onTerminal(file *os.File) bool {
	info, err := file.Stat()
	return err == nil && info.Mode()&os.ModeCharDevice != 0 && os.Getenv("TERM") != "dumb" && os.Getenv("CI") == ""
}

func interactive() bool { return onTerminal(os.Stdin) && onTerminal(os.Stdout) }

// width counts the characters a painted text shows.
func width(text string) int {
	shown := 0
	for _, part := range strings.Split(text, "\x1b[") {
		shown += utf8.RuneCountInString(part)
	}
	if !strings.Contains(text, "\x1b[") {
		return shown
	}
	for i, part := range strings.Split(text, "\x1b[") {
		if i > 0 {
			shown -= strings.IndexByte(part, 'm') + 1
		}
	}
	return shown
}

func pad(text string, to int) string {
	return text + strings.Repeat(" ", max(to-width(text), 0))
}

func clip(text string, to int) string {
	if runes := []rune(text); len(runes) > to {
		return string(runes[:to-1]) + "…"
	}
	return text
}
