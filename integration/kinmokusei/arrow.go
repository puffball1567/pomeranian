package kirbridge

import (
	"fmt"
	"github.com/puffball1567/kinmokusei/internal/ast"
)

// A capture-free arrow needs no closure allocation. Lift its checked body
// into an ordinary KIR function, usable by direct calls or function references.
// Separate body scopes deliberately reject captured values until an explicit
// capture/lifetime representation is connected.
func callableDeclaration(raw ast.Declaration) (*ast.FunctionDecl, error) {
	if f, ok := raw.(*ast.FunctionDecl); ok {
		return f, nil
	}
	variable, ok := raw.(*ast.VariableDecl)
	if !ok {
		return nil, unsupported(raw, "only top-level scalar functions or const arrows are connected")
	}
	arrow, ok := variable.Value.(*ast.ArrowExpr)
	if !ok || !variable.Constant {
		return nil, unsupported(raw, "only top-level scalar functions or const arrows are connected")
	}
	return arrowDeclaration(variable, arrow), nil
}

func arrowDeclaration(variable *ast.VariableDecl, arrow *ast.ArrowExpr) *ast.FunctionDecl {
	f := &ast.FunctionDecl{Name: variable.Name, NameSpan: variable.NameSpan, Parameters: arrow.Parameters, ReturnType: arrow.ResolvedReturnType, Body: arrow.BlockBody, Span: variable.Span}
	if arrow.ExpressionBody != nil {
		var statement ast.Statement = &ast.ReturnStmt{Value: arrow.ExpressionBody, Span: arrow.Span}
		if arrow.ResolvedReturnType.Name == "void" {
			statement = &ast.ExpressionStmt{Value: arrow.ExpressionBody, Span: arrow.Span}
		}
		f.Body = &ast.BlockStmt{Statements: []ast.Statement{statement}, Span: arrow.Span}
	}
	return f
}

func (a *adapter) localArrow(variable *ast.VariableDecl) error {
	if !variable.Constant {
		return unsupported(variable, "local arrows require a const binding; reassignment is not connected")
	}
	f, err := callableDeclaration(variable)
	if err != nil {
		return err
	}
	// Resolve local identity independently from emitted names, including shadows
	// of top-level components and repeated local names in different functions.
	number := len(a.work)
	for suffix := 0; ; suffix++ {
		name := fmt.Sprintf("kir_lifted_%d_%d", number, suffix)
		exists := false
		for _, other := range a.module.Functions {
			if other.Name == name {
				exists = true
				break
			}
		}
		if !exists {
			f.Name = name
			break
		}
	}
	fn, err := a.functionSignature(f, f.Name)
	if err != nil {
		return err
	}
	a.localFunctions[key(variable.NameSpan)] = fn
	a.module.Functions = append(a.module.Functions, fn)
	a.work = append(a.work, functionWork{declaration: f, types: a.typeBindings, locals: a.localFunctions, ancestry: a.ancestry})
	return nil
}
