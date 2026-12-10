package main

func cppComplexSourceEvidence() []backendEvidence {
	return []backendEvidence{
		{"internal/cppfrontendtest/complex_values_test.go", "TestCPPFrontendComplexValuesDifferential"},
		{"internal/cppfrontendtest/complex_values_integration_test.go", "TestCPPFrontendComplexValuesModules"},
		{"internal/cppfrontendtest/complex_values_integration_test.go", "TestCPPFrontendComplexValuesEvaluationOrder"},
		{"internal/cppfrontendtest/complex_values_integration_test.go", "TestCPPFrontendComplexValuesLibrary"},
		{"internal/cppfrontendtest/complex_values_profile_test.go", "TestCPPFrontendComplexValuesNativeProfile"},
		{"internal/cppfrontendtest/complex_values_validation_test.go", "TestCPPFrontendComplexValuesRejections"},
		{"internal/cppfrontendtest/complex_values_validation_test.go", "TestCPPFrontendComplexValuesCompilerMemory"},
	}
}

const cppComplexScope = "Typed complex64/complex128 pairs with contextual two-component constructors, real/imag access, unary signs, matching-width arithmetic and equality, functions/callbacks, generic identity/comparable calls, conditional values and fixed-array/record arithmetic writes. Multiplication and Smith division calculate in binary64 with explicit rounding and defined zero/infinity behavior; components match handwritten Go by exact non-NaN bits and NaN classification at Clang O0/O2 and GCC O2. Source function imports, ordered stateful native scalar calls and private complex operations behind scalar C++/C APIs compose; generated/compiler paths have Koichiro, sanitizer and Valgrind checks."
const cppComplexRemaining = "Imaginary literal syntax, complex-width conversion, module constant folding, complex math/formatting, dynamic collections and owning boxes of complex values, std::complex/native/public complex ABI adapters, target FP/freestanding contracts and cross-target execution evidence."

func connectCPPBackendComplexValues(rows []backendCapability) {
	for i := range rows {
		if rows[i].ID != "complex-values" {
			continue
		}
		rows[i].Status = syntaxPartial
		rows[i].SourceStatus = syntaxUnsupported // Retained Kinmokusei bridge, not Pomeranian.
		rows[i].Scope = cppComplexScope
		rows[i].Remaining = "Retained Kinmokusei bridge connection and Go emission; " + cppComplexRemaining
		rows[i].Implementation = []string{"kir/complex_values.go", "kir/type_usage.go", "kir/scalar_types.go", "kir/validate_expression.go", "kir/validate.go", "kir/emit_cpp_expression.go", "kir/emit_cpp.go"}
		rows[i].Evidence = append([]backendEvidence{{"kir/complex_values_test.go", "TestComplexValuesValidationAndEmission"}, {"kir/complex_values_test.go", "TestComplexValuesRejections"}}, cppComplexSourceEvidence()...)
	}
}

func connectCPPSourceComplexValues(rows []backendCapability) {
	for i := range rows {
		switch rows[i].ID {
		case "complex-values":
			rows[i].Status, rows[i].SourceStatus = syntaxPartial, syntaxPartial
			rows[i].Scope, rows[i].Remaining = cppComplexScope, cppComplexRemaining
			rows[i].Implementation = []string{"frontend/cpp/complex_values.cpp", "frontend/cpp/complex_values.hpp", "frontend/cpp/scalar_types.cpp", "frontend/cpp/parser.cpp", "frontend/cpp/check.cpp", "frontend/cpp/lower.cpp", "frontend/cpp/arrays.cpp", "frontend/cpp/records.cpp", "frontend/cpp/value_writes.cpp"}
			rows[i].Evidence = cppComplexSourceEvidence()
		case "numeric-operations":
			rows[i].Scope += " " + cppComplexScope
			rows[i].Remaining = "Complex math/formatting and width conversion, broader floating builtins and target floating-point environment contracts; general effect-bearing values."
			rows[i].Implementation = append(rows[i].Implementation, "frontend/cpp/complex_values.cpp")
			rows[i].Evidence = append(rows[i].Evidence, cppComplexSourceEvidence()...)
		}
	}
}
