package main

const cppNumericConstraintScope = " Number/floating constraints provide matching-type addition, subtraction, multiplication, division, unary signs and six comparisons across eight fixed-width integers plus float32/float64; floating admits only the two float widths. Integer and floating constraints imply number, number implies ordered, and ordered implies comparable. Reverse forwarding, strings, booleans, complex/aggregate/resource type arguments and integer-only operators reject. Constrained C++ helpers retain wrapping/signed-division rules for integers and operation-level IEEE rounding for floats, including float zero division. Numeric declarations retain IEEE/fast-math checks even without a concrete float call. There is no boxed numeric runtime or dynamic arithmetic dispatch."

func connectCPPNumericConstraints(rows []backendCapability, source bool) {
	for i := range rows {
		switch rows[i].ID {
		case "portable-generics", "numeric-operations", "floating-point":
		case "direct-functions":
			if !source {
				continue
			}
		default:
			continue
		}
		rows[i].Scope += cppNumericConstraintScope
		if source {
			rows[i].Scope += " Type/value defaults, concrete contextual callbacks, fixed arrays, rest packs, copyable loops, local compound arithmetic and source re-exports compose. A 1,097-pair ten-type matrix compares fifteen full values and three flags per type, plus four extra results per float width, against handwritten Go with contraction enabled; only arithmetic NaN payload/sign are classification-normalized. Generic record declarations, dynamic-container compound updates, expression-valued numeric increment/decrement, polymorphic function values and overload groups retain their existing limits."
			rows[i].Implementation = append(rows[i].Implementation, "frontend/cpp/parser.cpp", "frontend/cpp/check.cpp", "frontend/cpp/generic_types.cpp", "frontend/cpp/generic_defaults.cpp", "frontend/cpp/generic_function_values.cpp", "frontend/cpp/lower.cpp")
			rows[i].Evidence = append(rows[i].Evidence, backendEvidence{"internal/cppfrontendtest/numeric_constraints_test.go", "TestCPPFrontendNumericConstraints"})
		} else {
			rows[i].Implementation = append(rows[i].Implementation, "kir/numeric_constraints.go", "kir/scalar_types.go", "kir/generic_loops.go", "kir/emit_cpp.go", "kir/emit.go")
			rows[i].Evidence = append(rows[i].Evidence, backendEvidence{"kir/numeric_constraints_test.go", "TestNumericConstraintValidationAndTransport"})
		}
	}
}
