package main

import (
	"go/ast"
	"go/parser"
	"go/token"
	"io/fs"
	"os"
	"os/exec"
	"path"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
)

const featureTests = "tests/feature/"

// Changes to these can break any test.
var runEverything = []string{"go.mod", "go.sum", "bootstrap/", "guards/", "database/migrations/", "database/schema/", "tests/tests.go"}

// keywords maps words in a file's path to test domains, for code whose folder is
// not named after its tests.
var keywords = map[string][]string{
	"folio": {"ledger"}, "stays/": {"ledger"}, "audit": {"ledger"}, "payment": {"ledger"},
	"guest": {"ledger", "guestapp"}, "concierge": {"guestapp", "aiassistant"}, "registration": {"guestapp"},
	"event": {"facilities"}, "documents/": {"ledger", "commissions"}, "payout": {"commissions", "owners"},
	"company": {"cityledger"}, "companies": {"cityledger"}, "ar_": {"cityledger"},
	"/ai": {"aiassistant"}, "staffai": {"aiassistant"}, "apitoken": {"apiaccess"}, "api_token": {"apiaccess"},
	"webhook": {"webhooks"}, "meal": {"meals"}, "lock": {"doorlocks"}, "keyport": {"doorlocks"},
	"integrations/bukku": {"accounting"}, "integrations/myinvois": {"einvoice"}, "notification": {"ledger"},
}

// testPackages returns every folder that holds Go tests, as slash paths.
func testPackages(root string) []string {
	var found []string
	_ = filepath.WalkDir(root, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return nil
		}
		if d.IsDir() && p != root && (strings.HasPrefix(d.Name(), ".") || slices.Contains([]string{"node_modules", "public", "storage", "vendor"}, d.Name())) {
			return filepath.SkipDir
		}
		if strings.HasSuffix(p, "_test.go") {
			rel, _ := filepath.Rel(root, filepath.Dir(p))
			found = append(found, filepath.ToSlash(rel))
		}
		return nil
	})
	slices.Sort(found)
	return slices.Compact(found)
}

// changedFiles lists files that differ from the code on the remote: commits not
// pushed yet, uncommitted edits and new files.
func changedFiles() ([]string, error) {
	base := "HEAD"
	if out, err := exec.Command("git", "merge-base", "HEAD", "origin/main").Output(); err == nil {
		base = strings.TrimSpace(string(out))
	}
	var files []string
	for _, args := range [][]string{
		{"diff", "--name-only", "--no-renames", "-z", base},
		{"ls-files", "--others", "--exclude-standard", "-z"},
	} {
		out, err := exec.Command("git", args...).Output()
		if err != nil {
			return nil, err
		}
		files = append(files, strings.FieldsFunc(string(out), func(r rune) bool { return r == 0 })...)
	}
	slices.Sort(files)
	return slices.Compact(files), nil
}

// affected picks the test packages the changed files can break.
//
// shortcut: it follows a symbol to its direct users only, and method calls by
// folder only; `laravel test full` covers the rest.
func affected(root string, changed, packages []string) []string {
	picked := map[string]bool{}
	pick := func(pkg string) bool {
		if slices.Contains(packages, pkg) {
			picked[pkg] = true
			return true
		}
		return false
	}
	symbols := map[string][]string{} // Import path to the exported names its changed files declare.
	appChanged := false
	for _, file := range changed {
		if slices.ContainsFunc(runEverything, func(p string) bool { return strings.HasPrefix(file, p) }) {
			return packages
		}
		isView := strings.HasPrefix(file, "resources/views/")
		if !strings.HasSuffix(file, ".go") && !isView {
			continue
		}
		pick(path.Dir(file))
		if !strings.HasPrefix(file, "scripts/") {
			appChanged = appChanged || !strings.HasPrefix(file, "tests/")
			pickDomains(file, pick)
		}
		if names := exportedNames(filepath.Join(root, file)); len(names) > 0 {
			pkg := "app/" + path.Dir(file)
			symbols[pkg] = append(symbols[pkg], names...)
		}
	}
	for _, user := range usersOf(root, symbols) {
		pick(path.Dir(user))
		pickDomains(user, pick)
	}
	if appChanged {
		// The app must still boot and keep its layout rules.
		pick(featureTests + "platform")
		pick("tests/architecture")
	}
	return slices.DeleteFunc(slices.Clone(packages), func(p string) bool { return !picked[p] })
}

func pickDomains(file string, pick func(string) bool) {
	for _, part := range strings.Split(path.Dir(file), "/") {
		pick(featureTests + part)
	}
	if strings.HasPrefix(file, "tests/") {
		return
	}
	name := strings.TrimSuffix(path.Base(file), ".go")
	pick(featureTests + name)
	for word, domains := range keywords {
		if strings.Contains(file, word) {
			for _, domain := range domains {
				pick(featureTests + domain)
			}
		}
	}
}

func exportedNames(file string) []string {
	if strings.HasSuffix(file, "_test.go") {
		return nil
	}
	parsed, err := parser.ParseFile(token.NewFileSet(), file, nil, parser.SkipObjectResolution)
	if err != nil {
		return nil // Deleted, or does not compile: the tests will say so.
	}
	var names []string
	add := func(ids ...*ast.Ident) {
		for _, id := range ids {
			if id.IsExported() {
				names = append(names, id.Name)
			}
		}
	}
	for _, decl := range parsed.Decls {
		switch d := decl.(type) {
		case *ast.FuncDecl:
			if d.Recv == nil {
				add(d.Name)
			}
		case *ast.GenDecl:
			for _, spec := range d.Specs {
				switch s := spec.(type) {
				case *ast.TypeSpec:
					add(s.Name)
				case *ast.ValueSpec:
					add(s.Names...)
				}
			}
		}
	}
	return names
}

// usersOf finds the files that use any of the symbols, as slash paths.
func usersOf(root string, symbols map[string][]string) []string {
	if len(symbols) == 0 {
		return nil
	}
	uses := map[string]*regexp.Regexp{}
	for pkg, names := range symbols {
		uses[pkg] = regexp.MustCompile(`\b` + path.Base(pkg) + `\.(` + strings.Join(names, "|") + `)\b`)
	}
	var users []string
	_ = filepath.WalkDir(root, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return nil
		}
		if d.IsDir() {
			if p != root && (strings.HasPrefix(d.Name(), ".") || slices.Contains([]string{"node_modules", "public", "resources", "storage", "bootstrap", "scripts"}, d.Name())) {
				return filepath.SkipDir
			}
			return nil
		}
		if !strings.HasSuffix(p, ".go") {
			return nil
		}
		src, err := os.ReadFile(p)
		if err != nil {
			return nil
		}
		for pkg, use := range uses {
			if strings.Contains(string(src), `"`+pkg+`"`) && use.Match(src) {
				rel, _ := filepath.Rel(root, p)
				users = append(users, filepath.ToSlash(rel))
				break
			}
		}
		return nil
	})
	return users
}
