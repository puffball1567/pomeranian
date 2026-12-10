package kir

func hasEqualParameters(function Function) bool {
	for lower, order := range function.ParameterOrders {
		reverse := function.ParameterOrders[order.Upper]
		if !order.Strict && !reverse.Strict && reverse.Upper == lower {
			return true
		}
	}
	return false
}

// Koichiro records <= predicates as bounds. Expose both directions of equality
// in control-flow guards, using only scalar atoms that are safe to read twice.
func (proof cppContractProof) guard(e Expression) Expression {
	if !proof.equalityGuards || e.Op != "binary" {
		return e
	}
	left, right := e.Arguments[0], e.Arguments[1]
	switch e.Operator {
	case "&&", "||":
		e.Arguments = []Expression{proof.guard(left), proof.guard(right)}
	case "==", "!=":
		if contractInteger(commonOperandType(left.Type, right.Type)) && equalityGuardAtom(left) && equalityGuardAtom(right) {
			bound := "<="
			if e.Operator == "==" {
				e.Operator = "&&"
			} else {
				e.Operator = "||"
				bound = "<"
			}
			e.Arguments = []Expression{
				{Op: "binary", Type: e.Type, Operator: bound, Arguments: []Expression{left, right}},
				{Op: "binary", Type: e.Type, Operator: bound, Arguments: []Expression{right, left}},
			}
		}
	}
	return e
}

func equalityGuardAtom(e Expression) bool {
	return e.Op == "variable" || e.Op == "constant"
}
