package kir

import "fmt"

func checkedArithmeticType(t Type) Type {
	return RecordType([]RecordField{{Name: "overflow", Type: TypeBool}, {Name: "value", Type: t}})
}

func validateCheckedArithmetic(e Expression) error {
	return validateFunctionCheckedArithmetic(Function{}, e)
}

func validateFunctionCheckedArithmetic(function Function, e Expression) error {
	if len(e.Arguments) != 2 {
		return fmt.Errorf("checked arithmetic requires two operands")
	}
	t := e.Arguments[0].Type
	integer := isRuntimeInteger(t) || integerParameterConstraint(typeParameterConstraint(function, t))
	if !integer || e.Arguments[1].Type != t || e.Type != checkedArithmeticType(t) {
		return fmt.Errorf("checked arithmetic operand/result type mismatch")
	}
	if e.Name != "" || e.Target != "" || e.Value != "" || e.Operator != "" || e.Intrinsic != "" || len(e.Fields) != 0 || len(e.TypeArguments) != 0 {
		return fmt.Errorf("checked arithmetic carries unrelated metadata")
	}
	return nil
}

func emitCPPCheckedArithmetic(e Expression, args []string) string {
	op := map[string]string{"checked-add": "add", "checked-sub": "sub", "checked-mul": "mul"}[e.Op]
	// Separate declarations preserve source ordering and evaluate each operand once.
	// The compiler builtin writes the truncated result even when overflow is true.
	return fmt.Sprintf("([&]() noexcept -> %s { const auto kir_checked_left = %s; const auto kir_checked_right = %s; %s kir_checked_result{}; kir_checked_result.F0 = __builtin_%s_overflow(kir_checked_left, kir_checked_right, &kir_checked_result.F1); return kir_checked_result; }())", cppType(e.Type), args[0], args[1], cppType(e.Type), op)
}
