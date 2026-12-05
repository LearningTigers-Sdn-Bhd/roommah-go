package architecture_test

import (
	"go/ast"
	"go/parser"
	"go/token"
	"io/fs"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
)

// Functions ending in Tx expect the caller to hold a transaction and the right locks.
// Only code inside app/actions may call them; handlers, jobs and commands use the
// safe entry points that open the transaction themselves.
func TestOnlyActionsCallTxFunctions(t *testing.T) {
	root := filepath.Join("..", "..")
	err := filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			switch d.Name() {
			case "node_modules", "storage", "vendor", ".git", "public", "resources", "actions":
				return filepath.SkipDir
			}
			return nil
		}
		if !strings.HasSuffix(path, ".go") {
			return nil
		}
		f, err := parser.ParseFile(token.NewFileSet(), path, nil, parser.SkipObjectResolution)
		if err != nil {
			return err
		}
		actionImports := map[string]bool{}
		for _, is := range f.Imports {
			p, _ := strconv.Unquote(is.Path.Value)
			if !strings.HasPrefix(p, "app/actions/") {
				continue
			}
			name := filepath.Base(p)
			if is.Name != nil {
				name = is.Name.Name
			}
			actionImports[name] = true
		}
		ast.Inspect(f, func(n ast.Node) bool {
			se, ok := n.(*ast.SelectorExpr)
			if !ok {
				return true
			}
			if x, ok := se.X.(*ast.Ident); ok && actionImports[x.Name] && strings.HasSuffix(se.Sel.Name, "Tx") {
				t.Errorf("%s calls %s.%s; call the action that opens the transaction instead", path, x.Name, se.Sel.Name)
			}
			return true
		})
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
}
