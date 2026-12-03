package main

func connectCPPSourceFloatingConstants(rows []backendCapability) {
	for i := range rows {
		switch rows[i].ID {
		case "floating-point", "constants", "global-initialization", "numeric-operations", "multiple-results", "aggregates", "arrays", "named-types", "cpp-freestanding":
		default:
			continue
		}
		rows[i].Scope += " Module float32/float64 constants support finite decimal literals, representation-preserving scalar bitCast, fixed-integer and floating-width conversions, checked conversion to fixed integers, arithmetic, comparisons, classification, min/max, abs/floor/ceil/trunc/round, copySign and nextAfter/nextUp/nextDown. Floating results retain their width and use integer-bit representations, including negative zero, subnormals, infinities and NaNs. Aggregate equality and searches use floating equality rather than bit identity. Constants compose with modules, defaults, fixed arrays, records, tuples, pure shape expressions and integer-only freestanding output. Runtime/user-defined calls, transcendental math, byte-array bit casts and arbitrary constexpr execution remain outside this folding subset. The checker requires IEEE binary32/binary64, round-to-nearest and gradual underflow; arithmetic NaN payloads remain unspecified."
		rows[i].Implementation = append(rows[i].Implementation, "frontend/cpp/constant_floating.cpp", "frontend/cpp/constant_floating.hpp", "frontend/cpp/constant_floating_math.cpp", "frontend/cpp/constant_floating_values.cpp", "frontend/cpp/constant_floating_values.hpp", "frontend/cpp/constant_evaluation.cpp", "frontend/cpp/module_constants.cpp", "frontend/cpp/constant_aggregates.cpp", "frontend/cpp/constant_bounds.cpp")
		rows[i].Evidence = append(rows[i].Evidence,
			backendEvidence{"internal/cppfrontendtest/floating_constants_test.go", "TestCPPFrontendFloatingConstants"},
			backendEvidence{"internal/cppfrontendtest/floating_constants_test.go", "TestCPPFrontendFloatingConstantsFreestanding"},
			backendEvidence{"internal/cppfrontendtest/floating_constants_validation_test.go", "TestCPPFrontendFloatingConstantShapes"},
			backendEvidence{"internal/cppfrontendtest/floating_constants_validation_test.go", "TestCPPFrontendFloatingConstantRejections"},
			backendEvidence{"internal/cppfrontendtest/floating_constants_validation_test.go", "TestCPPFrontendFloatingConstantScalarBoundary"},
			backendEvidence{"internal/cppfrontendtest/floating_constants_validation_test.go", "TestCPPFrontendConstantBitCastNative"},
			backendEvidence{"internal/cppfrontendtest/floating_constants_validation_test.go", "TestCPPFrontendFloatingConstantsModules"},
			backendEvidence{"internal/cppfrontendtest/floating_constants_validation_test.go", "TestCPPFrontendFloatingConstantsCompilerMemory"},
			backendEvidence{"internal/cppfrontendtest/floating_math_constants_test.go", "TestCPPFrontendFloatingMathConstants"},
			backendEvidence{"internal/cppfrontendtest/floating_math_constants_test.go", "TestCPPFrontendFloatingMathConstantExtent"},
			backendEvidence{"internal/cppfrontendtest/floating_math_constants_test.go", "TestCPPFrontendFloatingMathConstantRejections"})
	}
}
