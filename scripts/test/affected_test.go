package main

import (
	"os"
	"path/filepath"
	"slices"
	"testing"
)

func TestAffectedPicksOnlyTheTestsAChangeCanBreak(t *testing.T) {
	root := t.TempDir()
	for name, src := range map[string]string{
		"actions/ledger/void.go":            "package ledger\nfunc VoidLine() {}\n",
		"actions/ledger/other.go":           "package ledger\nfunc Other() {}\n",
		"models/folio.go":                   "package models\ntype Folio struct{}\n",
		"handlers/portal/bills/b.go":        "package bills\nimport \"app/actions/ledger\"\nvar _ = ledger.VoidLine\n",
		"tests/feature/reports/r_test.go":   "package r\nimport \"app/models\"\nvar _ models.Folio\n",
		"tests/feature/ledger/l_test.go":    "package l\n",
		"tests/feature/portal/p_test.go":    "package p\n",
		"tests/feature/platform/pl_test.go": "package pl\n",
		"tests/feature/owners/o_test.go":    "package o\n",
	} {
		file := filepath.Join(root, name)
		if err := os.MkdirAll(filepath.Dir(file), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(file, []byte(src), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	packages := testPackages(root)

	for _, test := range []struct {
		name    string
		changed []string
		want    []string
	}{
		{"its own domain and the handlers that use it", []string{"actions/ledger/void.go"}, []string{"ledger", "platform", "portal"}},
		{"a sibling file nobody else uses", []string{"actions/ledger/other.go"}, []string{"ledger", "platform"}},
		{"a model, through the tests that use it and its name", []string{"models/folio.go"}, []string{"ledger", "platform", "reports"}},
		{"a test file", []string{"tests/feature/owners/o_test.go"}, []string{"owners"}},
		{"a deleted file", []string{"handlers/portal/gone/gone.go"}, []string{"platform", "portal"}},
		{"docs and frontend", []string{"README.md", "resources/js/app.tsx"}, nil},
		{"a migration runs everything", []string{"database/migrations/x.go"}, []string{"ledger", "owners", "platform", "portal", "reports"}},
	} {
		var got []string
		for _, pkg := range affected(root, test.changed, packages) {
			got = append(got, filepath.Base(pkg))
		}
		if !slices.Equal(got, test.want) {
			t.Errorf("%s: got %v, want %v", test.name, got, test.want)
		}
	}
}
