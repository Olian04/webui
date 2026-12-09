package webui_test

import (
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"io/fs"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
)

// Every error that the library makes is a named package-level value or type, or wraps one with %w, so
// that a caller can tell it from another by what it is and not by its words. This test reads the library's
// own source and fails on what breaks that, naming the file and line:
//
//   - errors.New anywhere but as the value of a package-level var;
//   - fmt.Errorf whose format has no %w;
//   - a panic of a string, which is a message and not an error;
//   - a decision made on what an error says: strings.Contains of an Error(), or Error() compared with ==.
//
// There is no list of exceptions. One has to be argued here, where it is read.

// libraryFiles is the non-test, non-generated Go files of pkg and internal.
func libraryFiles(t *testing.T) []string {
	t.Helper()

	var files []string
	for _, root := range []string{"../pkg", "../internal"} {
		err := filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
			if err != nil {
				return err //nolint:wrapcheck // the walk's own error, in a test
			}
			if d.IsDir() || !strings.HasSuffix(path, ".go") || strings.HasSuffix(path, "_test.go") || strings.HasSuffix(path, "_templ.go") {
				return nil
			}
			files = append(files, path)
			return nil
		})
		if err != nil {
			t.Fatal(err)
		}
	}
	return files
}

// call is the package and function of a call such as errors.New(...), or empty if it is not of that form.
func call(n ast.Node) (pkg, fn string, c *ast.CallExpr) {
	c, ok := n.(*ast.CallExpr)
	if !ok {
		return "", "", nil
	}
	if id, ok := c.Fun.(*ast.Ident); ok {
		return "", id.Name, c
	}
	sel, ok := c.Fun.(*ast.SelectorExpr)
	if !ok {
		return "", "", nil
	}
	id, ok := sel.X.(*ast.Ident)
	if !ok {
		return "", sel.Sel.Name, c
	}
	return id.Name, sel.Sel.Name, c
}

// isText is whether an expression is a string made of text in the source: a literal, a concatenation of one, or a Sprintf.
func isText(e ast.Expr) bool {
	switch e := e.(type) {
	case *ast.BasicLit:
		return e.Kind == token.STRING
	case *ast.BinaryExpr:
		return e.Op == token.ADD && (isText(e.X) || isText(e.Y))
	case *ast.CallExpr:
		pkg, fn, _ := call(e)
		return pkg == "fmt" && fn == "Sprintf"
	}
	return false
}

// isErrorText is whether an expression is x.Error(), the words of an error.
func isErrorText(e ast.Expr) bool {
	_, fn, c := call(e)
	return c != nil && fn == "Error" && len(c.Args) == 0
}

func TestEveryErrorIsNamed(t *testing.T) {
	t.Parallel()

	fset := token.NewFileSet()
	for _, file := range libraryFiles(t) {
		f, err := parser.ParseFile(fset, file, nil, 0)
		if err != nil {
			t.Fatal(err)
		}
		named := map[ast.Node]bool{} // the errors.New that is the value of a package-level var
		for _, d := range f.Decls {
			g, ok := d.(*ast.GenDecl)
			if !ok || g.Tok != token.VAR {
				continue
			}
			for _, s := range g.Specs {
				for _, v := range s.(*ast.ValueSpec).Values {
					named[v] = true
				}
			}
		}
		at := func(n ast.Node) string { return fmt.Sprintf("%s:%d", file, fset.Position(n.Pos()).Line) }
		ast.Inspect(f, func(n ast.Node) bool {
			switch n := n.(type) {
			case *ast.BinaryExpr:
				if (n.Op == token.EQL || n.Op == token.NEQ) && (isErrorText(n.X) || isErrorText(n.Y)) {
					t.Errorf("%s: an error is compared by its words: give it a name and use errors.Is", at(n))
				}
			case *ast.CallExpr:
				pkg, fn, c := call(n)
				switch {
				case pkg == "errors" && fn == "New" && !named[n]:
					t.Errorf("%s: errors.New outside a package-level var: name the error, as var ErrX = errors.New(...)", at(n))
				case pkg == "fmt" && fn == "Errorf":
					format, ok := c.Args[0].(*ast.BasicLit)
					if !ok {
						t.Errorf("%s: fmt.Errorf with a format that is not a literal: it must wrap a named error with %%w", at(n))
						break
					}
					if s, err := strconv.Unquote(format.Value); err != nil || !strings.Contains(s, "%w") {
						t.Errorf("%s: fmt.Errorf with no %%w makes an error with no name: wrap one", at(n))
					}
				case pkg == "" && fn == "panic" && len(c.Args) == 1 && isText(c.Args[0]):
					t.Errorf("%s: a panic of a string: panic with an error value", at(n))
				case pkg == "strings" && fn == "Contains" && len(c.Args) > 0 && isErrorText(c.Args[0]):
					t.Errorf("%s: strings.Contains of an error's words: give the error a name and use errors.Is", at(n))
				}
			}
			return true
		})
	}
}
