package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func write(t *testing.T, dir, name, src string) {
	t.Helper()
	path := filepath.Join(dir, name)
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(src), 0o644); err != nil {
		t.Fatal(err)
	}
}

func goFunction(name string, bodyLines int) string {
	return "func " + name + "() {\n" + strings.Repeat("\t_ = 1\n", bodyLines) + "}\n"
}

func TestSizeLimits(t *testing.T) {
	dir := t.TempDir()
	write(t, dir, "ok.go", "package x\n\n"+goFunction("Small", 10))
	write(t, dir, "long_func.go", "package x\n\n"+goFunction("Long", 80))
	write(t, dir, "excused_func.go", "package x\n\n// why: a generated lookup table.\n"+goFunction("Table", 80))
	write(t, dir, "soft.tsx", strings.Repeat("x\n", 250))
	write(t, dir, "hard.ts", strings.Repeat("x\n", 350))
	write(t, dir, "excused.ts", "// why: a fixture.\n"+strings.Repeat("x\n", 350))
	write(t, dir, "resources/js/components/ui/big.tsx", strings.Repeat("x\n", 900))

	findings, err := check(dir)
	if err != nil {
		t.Fatal(err)
	}

	got := map[string]bool{}
	for _, f := range findings {
		got[filepath.Base(strings.Fields(f.msg)[0])+map[bool]string{true: " hard", false: " soft"}[f.hard]] = true
	}
	want := map[string]bool{"long_func.go: hard": true, "soft.tsx soft": true, "hard.ts hard": true}
	if len(got) != len(want) {
		t.Fatalf("findings = %v, want %v", got, want)
	}
	for key := range want {
		if !got[key] {
			t.Errorf("missing finding %q in %v", key, got)
		}
	}
}
