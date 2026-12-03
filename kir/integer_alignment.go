package kir

import (
	"fmt"
	"strings"
)

func integerAlignmentMode(op string) int {
	switch op {
	case "integer-bit-ceil-checked":
		return 0
	case "integer-align-up":
		return 1
	case "integer-align-down":
		return 2
	case "integer-is-aligned":
		return 3
	}
	return -1
}

func moduleUsesIntegerAlignment(m Module) bool {
	found := false
	for _, f := range m.Functions {
		walkStatementExpressions(f.Body, func(e Expression) { found = found || integerAlignmentMode(e.Op) >= 0 })
	}
	return found
}

func validateIntegerAlignment(f Function, e Expression) error {
	mode := integerAlignmentMode(e.Op)
	arity := 2
	if mode == 0 {
		arity = 1
	}
	if mode < 0 || len(e.Arguments) != arity || e.Name != "" || e.Target != "" || e.Value != "" || e.Operator != "" || e.Intrinsic != "" || len(e.Fields) != 0 || len(e.TypeArguments) != 0 {
		return fmt.Errorf("checked bit ceiling/alignment arity or metadata mismatch")
	}
	t := e.Arguments[0].Type
	if (!satisfiesIntegerConstraint(f, t, "unsignedInteger") && !(mode == 0 && isNativeEnum(t))) || (arity == 2 && e.Arguments[1].Type != t) {
		return fmt.Errorf("alignment requires matching unsigned integers and constraints")
	}
	want := integerSafeResultType(t)
	if mode == 3 {
		want = TypeBool
	}
	if e.Type != want {
		return fmt.Errorf("checked bit ceiling/alignment result type mismatch")
	}
	return nil
}

func emitCPPIntegerAlignment(e Expression, args []string) string {
	var out strings.Builder
	fmt.Fprintf(&out, "([&]() noexcept -> %s { const %s kir_alignment_value = %s; ", cppType(e.Type), cppType(e.Arguments[0].Type), args[0])
	if len(args) == 2 {
		fmt.Fprintf(&out, "const %s kir_alignment_boundary = %s; ", cppType(e.Arguments[1].Type), args[1])
	}
	fmt.Fprintf(&out, "return kir_integer_alignment<%s, %d>(kir_alignment_value", cppType(e.Type), integerAlignmentMode(e.Op))
	if len(args) == 2 {
		out.WriteString(", kir_alignment_boundary")
	}
	out.WriteString("); }())")
	return out.String()
}
