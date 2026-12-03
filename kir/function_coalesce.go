package kir

import "fmt"

func validateFunctionCoalesce(e Expression) error {
	if !isFunctionValue(e.Type) || len(e.Arguments) != 2 {
		return fmt.Errorf("function-coalesce requires two typed callable operands")
	}
	if e.Operator != "" || e.Name != "" || e.Target != "" || e.Value != "" || e.Intrinsic != "" || len(e.TypeArguments) != 0 {
		return fmt.Errorf("function-coalesce cannot carry unrelated metadata")
	}
	for _, a := range e.Arguments {
		if a.Type != e.Type || !checkedSequenceArgument(a, false, true) {
			return fmt.Errorf("function-coalesce requires matching typed signatures without ownership operands")
		}
	}
	return nil
}

func emitFunctionCoalesce(e Expression, args []string, cpp bool) string {
	if cpp {
		return "([&]() noexcept -> " + cppType(e.Type) + " { auto kir_candidate = " + args[0] + "; if (kir_candidate != nullptr) return kir_candidate; return " + args[1] + "; }())"
	}
	return "func() " + goType(e.Type) + " { kirCandidate := " + args[0] + "; if kirCandidate != nil { return kirCandidate }; return " + args[1] + " }()"
}
