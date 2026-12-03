package compiler

import (
	"go/ast"
	"go/token"
	"go/types"
)

// A checked scalar variable has no address-evaluation side effects. Normalize
// updates to the same typed arithmetic and assignment used by ordinary source.
// Do not extend this rewrite to indexing, dereferencing or selectors: those
// need an address/lvalue representation with exactly-once evaluation first.
func lowerFreestandingIRUpdate(root *types.Package, info *types.Info, target ast.Expr, operation token.Token, operand FreestandingIRExpression, names map[*types.Var]string) (FreestandingIRStatement, bool) {
	identifier, ok := target.(*ast.Ident)
	if !ok {
		return FreestandingIRStatement{}, false
	}
	variable, ok := info.Uses[identifier].(*types.Var)
	if !ok {
		return FreestandingIRStatement{}, false
	}
	typ := freestandingIRTypeID(root, variable.Type())
	switch directCUnderlyingTypeID(typ) {
	case "i8", "i16", "i32", "i64", "u8", "u16", "u32", "u64":
	default:
		return FreestandingIRStatement{}, false
	}
	var operator string
	switch operation {
	case token.ADD_ASSIGN, token.INC:
		operator = "+"
	case token.SUB_ASSIGN, token.DEC:
		operator = "-"
	case token.MUL_ASSIGN:
		operator = "*"
	case token.QUO_ASSIGN:
		operator = "/"
	case token.REM_ASSIGN:
		operator = "%"
	case token.AND_ASSIGN:
		operator = "&"
	case token.OR_ASSIGN:
		operator = "|"
	case token.XOR_ASSIGN:
		operator = "^"
	case token.SHL_ASSIGN:
		operator = "<<"
	case token.SHR_ASSIGN:
		operator = ">>"
	case token.AND_NOT_ASSIGN:
		operator = "&^"
	default:
		return FreestandingIRStatement{}, false
	}
	name := freestandingIRBindingName(variable, names)
	if operation == token.INC || operation == token.DEC {
		operand.Type = typ
	}
	value := FreestandingIRExpression{Code: "binary", Type: typ, Operator: operator,
		Arguments: []FreestandingIRExpression{{Code: "variable", Type: typ, Name: name}, operand}}
	return FreestandingIRStatement{Code: "assign", Name: name, Type: typ, Expression: &value}, true
}
