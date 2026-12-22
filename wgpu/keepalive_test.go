//go:build !js

package wgpu

import (
	"go/ast"
	"go/build"
	"go/parser"
	"go/token"
	"testing"

	"github.com/stretchr/testify/require"
)

// TestKeepAlive checks that every function that passes the handle of an object to C
// also has a runtime.KeepAlive for the variable that object came from. Without it the
// finalizer can release the object while the C call still runs.
func TestKeepAlive(t *testing.T) {
	pkg, err := build.ImportDir(".", 0)
	require.NoError(t, err)

	fset := token.NewFileSet()

	var checked int
	for _, name := range append(pkg.GoFiles, pkg.CgoFiles...) {
		file, err := parser.ParseFile(fset, name, nil, 0)
		require.NoError(t, err)

		for _, decl := range file.Decls {
			// the caller of cPassTimestampWrites keeps the descriptor alive
			fn, ok := decl.(*ast.FuncDecl)
			if !ok || fn.Body == nil || fn.Name.Name == "cPassTimestampWrites" {
				continue
			}

			for _, use := range unkeptUses(fn) {
				t.Errorf("%s: missing runtime.KeepAlive(%s)", fset.Position(use.Pos()), use.Name)
			}
			checked++
		}
	}

	require.NotZero(t, checked)
}

func TestUnkeptUses(t *testing.T) {
	const source = `package p
		func ok(a, b *T, list []*T) {
			defer runtime.KeepAlive(a)
			defer runtime.KeepAlive(list)
			C.f(a.use().ref, b.use().ref)
			runtime.KeepAlive(b)
			for _, v := range list { C.f(v.Field.use().ref) }
		}
		func bad(early, never, desc *T) {
			runtime.KeepAlive(early)
			C.f(early.use().ref, never.use().ref)
			view := desc.View
			C.f(view.use().ref)
		}`

	file, err := parser.ParseFile(token.NewFileSet(), "", source, 0)
	require.NoError(t, err)

	require.Empty(t, unkeptUses(file.Decls[0].(*ast.FuncDecl)))

	var names []string
	for _, use := range unkeptUses(file.Decls[1].(*ast.FuncDecl)) {
		names = append(names, use.Name)
	}
	require.Equal(t, []string{"early", "never", "desc"}, names)
}

// unkeptUses returns the variables fn calls use() on that have neither a deferred nor a
// later runtime.KeepAlive.
func unkeptUses(fn *ast.FuncDecl) []*ast.Ident {
	// maps a local variable to the variable it was taken from
	origins := map[string]ast.Expr{}
	keptUntil := map[string]token.Pos{}

	var uses []*ast.Ident
	var usePos []token.Pos

	keepAlive := func(call *ast.CallExpr, until token.Pos) {
		if sel, ok := call.Fun.(*ast.SelectorExpr); ok && sel.Sel.Name == "KeepAlive" {
			name := rootIdent(call.Args[0]).Name
			keptUntil[name] = max(keptUntil[name], until)
		}
	}

	ast.Inspect(fn.Body, func(node ast.Node) bool {
		switch node := node.(type) {
		case *ast.RangeStmt:
			if value, ok := node.Value.(*ast.Ident); ok {
				origins[value.Name] = node.X
			}

		case *ast.AssignStmt:
			if name, ok := node.Lhs[0].(*ast.Ident); ok && node.Tok == token.DEFINE {
				if from, ok := node.Rhs[0].(*ast.SelectorExpr); ok {
					origins[name.Name] = from
				}
			}

		case *ast.DeferStmt:
			keepAlive(node.Call, fn.End())

		case *ast.CallExpr:
			keepAlive(node, node.Pos())

			if sel, ok := node.Fun.(*ast.SelectorExpr); ok && sel.Sel.Name == "use" {
				if ident := rootIdent(sel.X); ident != nil {
					uses = append(uses, ident)
					usePos = append(usePos, node.Pos())
				}
			}
		}

		return true
	})

	var unkept []*ast.Ident
	for i, ident := range uses {
		for origins[ident.Name] != nil {
			next := rootIdent(origins[ident.Name])
			if next == nil || next.Name == ident.Name {
				break
			}
			ident = next
		}

		if keptUntil[ident.Name] < usePos[i] {
			unkept = append(unkept, ident)
		}
	}

	return unkept
}

// rootIdent returns a for expressions like a.b.c or a[i].b.
func rootIdent(expr ast.Expr) *ast.Ident {
	for {
		switch e := expr.(type) {
		case *ast.Ident:
			return e
		case *ast.SelectorExpr:
			expr = e.X
		case *ast.IndexExpr:
			expr = e.X
		case *ast.CallExpr:
			expr = e.Fun
		default:
			return nil
		}
	}
}
