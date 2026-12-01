package analyzer

import (
	"go/ast"
	"go/types"
	"strings"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/passes/inspect"
	"golang.org/x/tools/go/ast/inspector"
)

const maxFanOut = 7

var Analyzer = &analysis.Analyzer{
	Name:     "ssdlint",
	Doc:      "checks Meilir Page-Jones Structured Systems Design rules",
	Requires: []*analysis.Analyzer{inspect.Analyzer},
	Run:      run,
}

func run(pass *analysis.Pass) (any, error) {
	insp := pass.ResultOf[inspect.Analyzer].(*inspector.Inspector)
	insp.Preorder([]ast.Node{(*ast.FuncDecl)(nil)}, func(n ast.Node) {
		fn := n.(*ast.FuncDecl)
		if fn.Body == nil || fn.Type == nil {
			return
		}
		checkFanOut(pass, fn)
		checkParameters(pass, fn)
	})
	return nil, nil
}

// hasDispatcherDirective reports whether the doc comment contains the
// ssdlint:dispatcher directive. CommentGroup.Text() strips directive-style
// comments (//word:word), so the raw comment text must be inspected.
func hasDispatcherDirective(doc *ast.CommentGroup) bool {
	if doc == nil {
		return false
	}
	for _, c := range doc.List {
		if strings.Contains(c.Text, "ssdlint:dispatcher") {
			return true
		}
	}
	return false
}

func checkFanOut(pass *analysis.Pass, fn *ast.FuncDecl) {
	if hasDispatcherDirective(fn.Doc) {
		return
	}
	uniqueCallees := make(map[types.Object]struct{})
	ast.Inspect(fn.Body, func(n ast.Node) bool {
		call, ok := n.(*ast.CallExpr)
		if !ok {
			return true
		}
		var ident *ast.Ident
		switch fun := call.Fun.(type) {
		case *ast.Ident:
			ident = fun
		case *ast.SelectorExpr:
			ident = fun.Sel
		}
		if ident != nil {
			if obj := pass.TypesInfo.Uses[ident]; obj != nil {
				switch obj.(type) {
				case *types.Builtin, *types.TypeName:
					// Builtins and type conversions are not calls to other functions.
				default:
					uniqueCallees[obj] = struct{}{}
				}
			}
		}
		return true
	})
	if len(uniqueCallees) > maxFanOut {
		pass.Reportf(fn.Pos(), "high fan-out: %s calls %d unique functions (Page-Jones recommends <= %d)",
			fn.Name.Name, len(uniqueCallees), maxFanOut)
	}
}
func checkParameters(pass *analysis.Pass, fn *ast.FuncDecl) {
	if fn.Type.Params == nil {
		return
	}
	for _, field := range fn.Type.Params.List {
		paramType := pass.TypesInfo.TypeOf(field.Type)
		if paramType == nil {
			continue
		}
		for _, nameIdent := range field.Names {
			paramObj := pass.TypesInfo.Defs[nameIdent]
			if paramObj == nil {
				continue
			}
			if basic, ok := paramType.Underlying().(*types.Basic); ok && basic.Kind() == types.Bool {
				if isUsedAsIfCondition(pass, fn.Body, paramObj) {
					pass.Reportf(nameIdent.Pos(),
						"control coupling: boolean flag '%s' dictates internal branching; consider splitting into two cohesive functions",
						nameIdent.Name)
				}
			}
			if st, fieldCount := underlyingStruct(paramType); st != nil && fieldCount > 1 {
				if singleField, isStamp := detectSingleFieldAccess(pass, fn.Body, paramObj); isStamp {
					pass.Reportf(nameIdent.Pos(),
						"stamp coupling: '%s' has %d fields but only '%s' is read; pass that field directly (Data Coupling)",
						nameIdent.Name, fieldCount, singleField)
				}
			}
		}
	}
}
func isUsedAsIfCondition(pass *analysis.Pass, body *ast.BlockStmt, paramObj types.Object) bool {
	found := false
	ast.Inspect(body, func(n ast.Node) bool {
		ifStmt, ok := n.(*ast.IfStmt)
		if !ok {
			return true
		}
		ast.Inspect(ifStmt.Cond, func(c ast.Node) bool {
			if id, ok := c.(*ast.Ident); ok && pass.TypesInfo.Uses[id] == paramObj {
				found = true
				return false
			}
			return true
		})
		return !found
	})
	return found
}
func underlyingStruct(t types.Type) (*types.Struct, int) {
	if ptr, ok := t.(*types.Pointer); ok {
		t = ptr.Elem()
	}
	if st, ok := t.Underlying().(*types.Struct); ok {
		return st, st.NumFields()
	}
	return nil, 0
}
func detectSingleFieldAccess(pass *analysis.Pass, body *ast.BlockStmt, paramObj types.Object) (string, bool) {
	accessed := make(map[string]struct{})
	usedWhole := false
	ast.Inspect(body, func(n ast.Node) bool {
		if sel, ok := n.(*ast.SelectorExpr); ok {
			if id, ok := sel.X.(*ast.Ident); ok && pass.TypesInfo.Uses[id] == paramObj {
				if selection, ok := pass.TypesInfo.Selections[sel]; ok && selection.Kind() == types.FieldVal {
					accessed[sel.Sel.Name] = struct{}{}
					return false
				}
				usedWhole = true
				return false
			}
		}
		if id, ok := n.(*ast.Ident); ok && pass.TypesInfo.Uses[id] == paramObj {
			usedWhole = true
		}
		return true
	})
	if !usedWhole && len(accessed) == 1 {
		for f := range accessed {
			return f, true
		}
	}
	return "", false
}
