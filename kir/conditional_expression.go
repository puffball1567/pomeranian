package kir

import "fmt"

// Select evaluates its condition once and exactly one value branch. Results
// are copyable values or explicit owner transfers with branch-aware joins. Operands
// may use declared generic values: call validation rejects owning type
// specializations, and expression validation checks parameter scope first.
// A direct generic result additionally needs a copyability constraint from its
// enclosing function; the context-free entry point cannot supply that proof.
func validateSelect(e Expression) error {
	return validateFunctionSelect(Function{}, e)
}

func validateFunctionSelect(function Function, e Expression) error {
	_, parameter := parameterTypeName(e.Type)
	copyableParameter := parameter && satisfiesTypeParameterConstraint(function, e.Type, "comparable")
	if (!copyableParameter && !ownerSelectionType(e.Type) && !isScalarRef(e.Type) && e.Type != TypeString && !isRuntimeType(e.Type) && !isComplex(e.Type) && !isTaggedUnion(e.Type) && !synchronizedCapability(e.Type) && !isSharedHandle(e.Type) && !isTask(e.Type) && !isMap(e.Type) && !isArray(e.Type) && !isDynamicArray(e.Type) && !isRecord(e.Type) && !isFunctionValue(e.Type)) || len(e.Arguments) != 3 {
		return fmt.Errorf("select requires a concrete or copy-bounded value result and three operands")
	}
	if e.Operator != "" || e.Name != "" || e.Target != "" || e.Value != "" || e.Intrinsic != "" || len(e.TypeArguments) != 0 {
		return fmt.Errorf("select cannot carry unrelated metadata")
	}
	if e.Arguments[0].Type != TypeBool || e.Arguments[1].Type != e.Type || e.Arguments[2].Type != e.Type {
		return fmt.Errorf("select requires a boolean condition and matching concrete branch types")
	}
	for i, a := range e.Arguments {
		if i > 0 && ownerSelectionType(e.Type) {
			if !ownerSelectionBranch(a) {
				return fmt.Errorf("select ownership/generic operands are not supported")
			}
			continue
		}
		if !conditionalBoxArgument(a) {
			return fmt.Errorf("select ownership/generic operands are not supported")
		}
	}
	return nil
}

func emitSelect(e Expression, args []string, cpp bool) string {
	if cpp {
		if ownerSelectionType(e.Type) || conditionalHasBox(e) {
			args = append([]string(nil), args...)
			for i := 1; i < 3; i++ {
				if ownerSelectionType(e.Type) && e.Arguments[i].Op == "variable" {
					args[i] = "std::move(" + args[i] + ")"
				}
			}
			return "([&]() -> " + cppType(e.Type) + " { if (" + cppControlCondition(e.Arguments[0], args[0]) + ") { return " + args[1] + "; } else { return " + args[2] + "; } }())"
		}
		return "static_cast<" + cppType(e.Type) + ">((" + args[0] + ") ? (" + args[1] + ") : (" + args[2] + "))"
	}
	return "func() " + goType(e.Type) + " { if " + args[0] + " { return " + args[1] + " }; return " + args[2] + " }()"
}
