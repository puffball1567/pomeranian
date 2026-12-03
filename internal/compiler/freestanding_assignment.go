package compiler

import (
	"fmt"
	"go/ast"
	"go/token"
	"go/types"
)

// A var specification starts all of its bindings after its initializers;
// successive specifications in a group are evaluated in source order.
func lowerFreestandingIRDeclaration(root *types.Package, info *types.Info, specification *ast.ValueSpec, names map[*types.Var]string, nextTemporary *int) ([]FreestandingIRStatement, bool) {
	if len(specification.Values) != 0 {
		lhs := make([]ast.Expr, len(specification.Names))
		for i, name := range specification.Names {
			lhs[i] = name
		}
		// Keep the checked identifier/expression nodes, so variable identity
		// and contextual constant types come from go/types, not spellings.
		return lowerFreestandingIRAssignment(root, info, &ast.AssignStmt{Tok: token.DEFINE, Lhs: lhs, Rhs: specification.Values}, names, nextTemporary)
	}
	var result []FreestandingIRStatement
	for _, name := range specification.Names {
		object, _ := info.Defs[name].(*types.Var)
		if object == nil {
			return nil, false
		}
		if name.Name == "_" {
			// A blank zero declaration has neither a binding nor evaluation.
			continue
		}
		result = append(result, FreestandingIRStatement{Code: "declare", Name: freestandingIRBindingName(object, names), Type: freestandingIRTypeID(root, object.Type())})
	}
	return result, true
}

// Lower identifier assignments in two phases. Every RHS is evaluated before
// any target is changed, then targets are written left to right (including
// repeated targets). Addressable targets and multi-result calls need distinct
// models and are deliberately not accepted here.
func lowerFreestandingIRAssignment(root *types.Package, info *types.Info, statement *ast.AssignStmt, names map[*types.Var]string, nextTemporary *int) ([]FreestandingIRStatement, bool) {
	if len(statement.Lhs) == 0 || len(statement.Lhs) != len(statement.Rhs) {
		return nil, false
	}
	var evaluation, writes []FreestandingIRStatement
	for index, lhs := range statement.Lhs {
		identifier, ok := lhs.(*ast.Ident)
		if !ok {
			return nil, false
		}
		expression, ok := lowerFreestandingIRExpressionWithNames(root, info, statement.Rhs[index], names)
		if !ok {
			return nil, false
		}
		if identifier.Name == "_" {
			// Discard is still an evaluation: calls and arithmetic traps must
			// not disappear merely because the result is not stored.
			evaluation = append(evaluation, FreestandingIRStatement{Code: "discard", Expression: &expression})
			continue
		}
		object, _ := info.Defs[identifier].(*types.Var)
		code := "declare"
		if statement.Tok != token.DEFINE || object == nil {
			object, _ = info.Uses[identifier].(*types.Var)
			code = "assign"
		}
		if object == nil {
			return nil, false
		}
		typ := freestandingIRTypeID(root, object.Type())
		if len(statement.Lhs) > 1 {
			// '$' cannot occur in checked Go names; the function-wide counter
			// is deterministic across scopes and independent of token offsets.
			name := fmt.Sprintf("$assignment%d", *nextTemporary)
			*nextTemporary++
			evaluation = append(evaluation, FreestandingIRStatement{Code: "declare", Name: name, Type: typ, Expression: &expression})
			value := FreestandingIRExpression{Code: "variable", Name: name, Type: typ}
			writes = append(writes, FreestandingIRStatement{Code: code, Name: freestandingIRBindingName(object, names), Type: typ, Expression: &value})
		} else {
			writes = append(writes, FreestandingIRStatement{Code: code, Name: freestandingIRBindingName(object, names), Type: typ, Expression: &expression})
		}
	}
	return append(evaluation, writes...), true
}
