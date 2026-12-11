package app

import (
	"go/ast"
	"go/parser"
	"go/token"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
)

// Every label in the app and the editor that names a key with Ctrl or Alt
// goes through editor.KeyNames, so a Mac shows Cmd and Option, the keys it
// has. Exempt are the keyboard shortcuts list (shortcuts.go), which
// keysForPlatform writes the same way when it is shown, and the bare
// "Ctrl+" and "Alt+" pieces KeyNames and the toolbar's Alt menus are made
// of.
func TestKeyLabelsGoThroughKeyNames(t *testing.T) {
	read := 0
	for _, dir := range []string{".", "../editor"} {
		files, err := filepath.Glob(filepath.Join(dir, "*.go"))
		if err != nil {
			t.Fatal(err)
		}
		for _, path := range files {
			if strings.HasSuffix(path, "_test.go") || filepath.Base(path) == "shortcuts.go" {
				continue
			}
			fset := token.NewFileSet()
			file, err := parser.ParseFile(fset, path, nil, 0)
			if err != nil {
				t.Fatal(err)
			}
			read++
			passed := map[*ast.BasicLit]bool{}
			ast.Inspect(file, func(n ast.Node) bool {
				call, ok := n.(*ast.CallExpr)
				if !ok {
					return true
				}
				name := ""
				switch f := call.Fun.(type) {
				case *ast.Ident:
					name = f.Name
				case *ast.SelectorExpr:
					name = f.Sel.Name
				}
				if name == "KeyNames" {
					for _, a := range call.Args {
						ast.Inspect(a, func(n ast.Node) bool {
							if lit, ok := n.(*ast.BasicLit); ok {
								passed[lit] = true
							}
							return true
						})
					}
				}
				return true
			})
			ast.Inspect(file, func(n ast.Node) bool {
				lit, ok := n.(*ast.BasicLit)
				if !ok || lit.Kind != token.STRING || passed[lit] {
					return true
				}
				v, err := strconv.Unquote(lit.Value)
				if err != nil || v == "Ctrl+" || v == "Alt+" {
					return true
				}
				if strings.Contains(v, "Ctrl+") || strings.Contains(v, "Alt+") {
					t.Errorf("%s: %q names a key without editor.KeyNames, so a Mac would show Ctrl or Alt", fset.Position(lit.Pos()), v)
				}
				return true
			})
		}
	}
	if read < 20 {
		t.Errorf("read only %d files", read)
	}
}
