// Command sizecheck enforces the size limits in AGENTS.md: it fails on a hard limit and warns on a soft one.
package main

import (
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
)

type limit struct{ soft, hard int }

var (
	goFile     = limit{250, 400}
	goTestFile = limit{400, 700}
	goFunc     = limit{40, 70}
	tsFile     = limit{200, 300}
)

var skipDirs = map[string]bool{
	".git": true, "node_modules": true, "vendor": true, "public": true, "storage": true, ".agents": true,
	"ssr": true, "ui": true, // bootstrap/ssr is build output; resources/js/components/ui comes from shadcn and coss ui.
}

type finding struct {
	hard bool
	msg  string
}

func main() {
	findings, err := check(".")
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(2)
	}
	failed := false
	for _, f := range findings {
		level := "warn"
		if f.hard {
			level, failed = "FAIL", true
		}
		fmt.Printf("%s %s\n", level, f.msg)
	}
	if failed {
		fmt.Println("Hard size limit exceeded. Split the code, or add a `// why:` comment (see AGENTS.md).")
		os.Exit(1)
	}
	fmt.Println("Size limits OK.")
}

func check(root string) ([]finding, error) {
	var findings []finding
	err := filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			if path != root && skipDirs[d.Name()] {
				return filepath.SkipDir
			}
			return nil
		}
		switch {
		case strings.HasSuffix(path, ".go"):
			found, err := checkGo(path)
			findings = append(findings, found...)
			return err
		case strings.HasSuffix(path, ".ts"), strings.HasSuffix(path, ".tsx"):
			src, err := os.ReadFile(path)
			if err != nil {
				return err
			}
			findings = append(findings, checkFile(path, string(src), tsFile)...)
		}
		return nil
	})
	return findings, err
}

func checkGo(path string) ([]finding, error) {
	src, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	lim := goFile
	if strings.HasSuffix(path, "_test.go") {
		lim = goTestFile
	}
	findings := checkFile(path, string(src), lim)

	fset := token.NewFileSet()
	file, err := parser.ParseFile(fset, path, src, parser.ParseComments)
	if err != nil {
		return nil, err
	}
	for _, decl := range file.Decls {
		fn, ok := decl.(*ast.FuncDecl)
		if !ok || fn.Body == nil {
			continue
		}
		lines := fset.Position(fn.End()).Line - fset.Position(fn.Pos()).Line + 1
		if f, isOver := over(fmt.Sprintf("%s: func %s", path, fn.Name.Name), lines, goFunc, hasWhy(fn.Doc)); isOver {
			findings = append(findings, f)
		}
	}
	return findings, nil
}

func checkFile(path, src string, lim limit) []finding {
	lines := strings.Count(src, "\n")
	head := strings.SplitN(src, "\n", 6)
	excused := false
	for _, line := range head[:min(5, len(head))] {
		excused = excused || strings.Contains(line, "// why:")
	}
	if f, isOver := over(path, lines, lim, excused); isOver {
		return []finding{f}
	}
	return nil
}

func over(what string, lines int, lim limit, excused bool) (finding, bool) {
	switch {
	case lines > lim.hard && !excused:
		return finding{hard: true, msg: fmt.Sprintf("%s has %d lines (hard limit %d)", what, lines, lim.hard)}, true
	case lines > lim.soft && !excused:
		return finding{msg: fmt.Sprintf("%s has %d lines (soft limit %d)", what, lines, lim.soft)}, true
	}
	return finding{}, false
}

func hasWhy(doc *ast.CommentGroup) bool {
	return doc != nil && strings.Contains(doc.Text(), "why:")
}
