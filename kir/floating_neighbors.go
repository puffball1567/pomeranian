package kir

import (
	"fmt"
	"strings"
)

func floatingNeighborArity(op string) int {
	switch op {
	case "copy-sign", "next-after":
		return 2
	case "next-up", "next-down":
		return 1
	}
	return 0
}

func validateFloatingNeighbor(f Function, e Expression) error {
	arity := floatingNeighborArity(e.Operator)
	if arity == 0 || len(e.Arguments) != arity || !satisfiesTypeParameterConstraint(f, e.Type, "floating") || e.Name != "" || e.Target != "" || e.Value != "" || e.Intrinsic != "" || len(e.TypeArguments) != 0 || len(e.Fields) != 0 {
		return fmt.Errorf("floating neighbors require a known operation, matching floating operands and no unrelated metadata")
	}
	for _, a := range e.Arguments {
		if a.Type != e.Type {
			return fmt.Errorf("floating neighbor operand/result type mismatch")
		}
	}
	return nil
}

func emitCPPFloatingNeighbor(e Expression, args []string) string {
	var out strings.Builder
	t := cppType(e.Type)
	// Stage exact-width scalar snapshots before the native call. The enclosing
	// lambda can propagate an operand's source exception normally.
	fmt.Fprintf(&out, "([&]() -> %s { const %s kir_neighbor_value = %s; ", t, t, args[0])
	if len(args) == 2 {
		fmt.Fprintf(&out, "const %s kir_neighbor_direction = %s; ", t, args[1])
	}
	switch e.Operator {
	case "copy-sign":
		out.WriteString("return std::copysign(kir_neighbor_value, kir_neighbor_direction);")
	case "next-after":
		out.WriteString("return std::nextafter(kir_neighbor_value, kir_neighbor_direction);")
	case "next-up":
		fmt.Fprintf(&out, "return std::nextafter(kir_neighbor_value, std::numeric_limits<%s>::infinity());", t)
	case "next-down":
		fmt.Fprintf(&out, "return std::nextafter(kir_neighbor_value, -std::numeric_limits<%s>::infinity());", t)
	}
	out.WriteString(" }())")
	return out.String()
}
