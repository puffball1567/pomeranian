package main

import "strings"

const cppOrderedNumericScope = " Ordered constraints admit eight fixed-width integers, float32/float64, owning byte strings and checked scoped native enums on the C++ path, with six matching-type comparisons. Integer constraints imply ordered and ordered implies comparable; reverse forwarding, mixed types, arithmetic, booleans, complex/aggregate/resource arguments and unconstrained function values reject. Conditional results admit direct parameters proven copyable by integer/comparable/ordered constraints; unconstrained results and owner-bearing operand trees remain rejected."

func connectCPPOrderedNumeric(rows []backendCapability, source bool) {
	for i := range rows {
		if rows[i].ID != "portable-generics" {
			if !source {
				continue
			}
			switch rows[i].ID {
			case "standard-library", "direct-functions", "closures-function-values", "source-module-imports":
			default:
				continue
			}
		}
		rows[i].Scope += cppOrderedNumericScope
		if source {
			rows[i].Scope += " Source type/value defaults, concrete contextual callbacks, fixed/dynamic array element positions, rest loops and re-exports preserve the constraint."
			rows[i].Implementation = append(rows[i].Implementation, "frontend/cpp/generic_types.cpp", "frontend/cpp/check.cpp", "frontend/cpp/parser.cpp", "frontend/cpp/source_stdlib_numeric.cpp")
			rows[i].Evidence = append(rows[i].Evidence, backendEvidence{"internal/cppfrontendtest/ordered_numeric_test.go", "TestCPPFrontendOrderedNumeric"})
		} else {
			rows[i].Implementation = append(rows[i].Implementation, "kir/ordered_constraint.go", "kir/scalar_types.go", "kir/emit_cpp.go", "kir/conditional_expression.go", "kir/validate_expression.go")
			rows[i].Evidence = append(rows[i].Evidence, backendEvidence{"kir/ordered_constraint_test.go", "TestOrderedConstraintValidationAndTransport"})
			rows[i].Evidence = append(rows[i].Evidence, backendEvidence{"kir/native_enum_ordering_test.go", "TestNativeEnumOrdering"})
		}
		if rows[i].ID == "standard-library" {
			rows[i].Scope = strings.ReplaceAll(rows[i].Scope, "normalize int64 endpoints", "normalize matching ordered endpoints with an int64 type default")
			rows[i].Scope += " Standard clamp propagates the first NaN in value/lower/upper order with exact payload bits, retains input signed-zero ties and compares strings by unsigned bytes; inclusive inRange is false for every NaN operand. A 308-triple × eleven-type handwritten Go matrix compares seven full values and eight flags per type."
			rows[i].Remaining = strings.ReplaceAll(rows[i].Remaining, "additional numeric widths and generic exports, ", "additional numeric/math utilities, ")
		}
	}
}
