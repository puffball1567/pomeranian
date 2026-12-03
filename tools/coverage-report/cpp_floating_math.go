package main

const cppFloatingMathScope = " Typed float32/float64 abs/floor/ceil/trunc/round preserve width, with half-away-from-zero round. Variadic floating min/max propagate NaN, specify signed-zero ties and stage every operand left-to-right exactly once, including after NaN. Contextual finite literals, aliases, callbacks, arrays, inferred scalar-owner borrows, relative modules and separate C++/scalar C ABI wrappers compose without allocation or JavaScript coercion."

func cppFloatingMathEvidence() []backendEvidence {
	return []backendEvidence{
		{"internal/cppfrontendtest/floating_math_test.go", "TestCPPFrontendFloatingMathDifferential"},
		{"internal/cppfrontendtest/floating_math_integration_test.go", "TestCPPFrontendFloatingMathModules"},
		{"internal/cppfrontendtest/floating_math_integration_test.go", "TestCPPFrontendFloatingMathLibrary"},
		{"internal/cppfrontendtest/floating_math_validation_test.go", "TestCPPFrontendFloatingMathCompilerMemory"},
		{"internal/cppfrontendtest/floating_math_validation_test.go", "TestCPPFrontendFloatingMathBindingAndRejections"},
		{"internal/cppfrontendtest/floating_math_ownership_test.go", "TestCPPFrontendFloatingMathOwnershipSequencing"},
	}
}

func connectCPPSourceFloatingMath(rows []backendCapability) {
	for i := range rows {
		if rows[i].ID != "floating-point" && rows[i].ID != "numeric-operations" {
			continue
		}
		rows[i].Scope += cppFloatingMathScope
		rows[i].Implementation = append(rows[i].Implementation, "frontend/cpp/floating_math.cpp", "frontend/cpp/minmax.cpp")
		rows[i].Evidence = append(rows[i].Evidence, cppFloatingMathEvidence()...)
	}
}
