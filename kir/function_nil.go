package kir

import "fmt"

func validateFunctionNil(e Expression) error {
	if e.Target != "" || e.Name != "" || e.Value != "" || e.Operator != "" || e.Intrinsic != "" || len(e.TypeArguments) != 0 {
		return fmt.Errorf("function nil operations cannot carry unrelated metadata")
	}
	if e.Op == "function-nil" {
		if !isFunctionValue(e.Type) || len(e.Arguments) != 0 {
			return fmt.Errorf("function-nil requires a typed callable and no operands")
		}
		return nil
	}
	if e.Type != TypeBool || len(e.Arguments) != 1 || !isFunctionValue(e.Arguments[0].Type) {
		return fmt.Errorf("function-isnil requires one typed callable and a bool result")
	}
	return nil
}

func emitFunctionNil(e Expression, args []string, cpp bool) string {
	if e.Op == "function-nil" {
		if cpp {
			return "static_cast<" + cppType(e.Type) + ">(nullptr)"
		}
		return "(" + goType(e.Type) + ")(nil)"
	}
	if cpp {
		// Stage the operand once, including observable callback factories, and
		// avoid native address-always-nonnull warnings for a function reference.
		return "([&]() noexcept -> bool { auto kir_function = " + args[0] + "; return kir_function == nullptr; }())"
	}
	return "(" + args[0] + " == nil)"
}
