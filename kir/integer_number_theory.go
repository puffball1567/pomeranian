package kir

import "fmt"

func integerNumberTheoryMode(op string) int {
	switch op {
	case "integer-midpoint":
		return 0
	case "integer-try-gcd":
		return 1
	case "integer-try-lcm":
		return 2
	}
	return -1
}

func moduleUsesIntegerNumberTheory(m Module) bool {
	found := false
	for _, f := range m.Functions {
		walkStatementExpressions(f.Body, func(e Expression) { found = found || integerNumberTheoryMode(e.Op) >= 0 })
	}
	return found
}

func validateIntegerNumberTheory(f Function, e Expression) error {
	mode := integerNumberTheoryMode(e.Op)
	if mode < 0 || len(e.Arguments) != 2 || e.Name != "" || e.Target != "" || e.Value != "" || e.Operator != "" || e.Intrinsic != "" || len(e.Fields) != 0 || len(e.TypeArguments) != 0 {
		return fmt.Errorf("midpoint/GCD/LCM arity or metadata mismatch")
	}
	t := e.Arguments[0].Type
	if !satisfiesIntegerConstraint(f, t, "integer") || e.Arguments[1].Type != t {
		return fmt.Errorf("midpoint/GCD/LCM require matching integer operands and constraints")
	}
	want := t
	if mode != 0 {
		want = integerSafeResultType(t)
	}
	if e.Type != want {
		return fmt.Errorf("midpoint/GCD/LCM result type mismatch")
	}
	return nil
}

func emitCPPIntegerNumberTheory(e Expression, args []string) string {
	return fmt.Sprintf("([&]() noexcept -> %s { const %s kir_number_left = %s; const %s kir_number_right = %s; return kir_integer_number_theory<%s, %d>(kir_number_left, kir_number_right); }())", cppType(e.Type), cppType(e.Arguments[0].Type), args[0], cppType(e.Arguments[1].Type), args[1], cppType(e.Type), integerNumberTheoryMode(e.Op))
}
