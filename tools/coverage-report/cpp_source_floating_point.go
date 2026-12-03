package main

func cppFloatingSourceEvidence() []backendEvidence {
	return []backendEvidence{
		{"internal/cppfrontendtest/floating_point_test.go", "TestCPPFrontendFloatingPointDifferential"},
		{"internal/cppfrontendtest/floating_point_test.go", "TestCPPFrontendFloatingPointNativeMemory"},
		{"internal/cppfrontendtest/floating_point_validation_test.go", "TestCPPFrontendFloatingPointRejections"},
		{"internal/cppfrontendtest/floating_point_validation_test.go", "TestCPPFrontendFloatingPointCompilerMemory"},
		{"internal/cppfrontendtest/floating_point_validation_test.go", "TestCPPFrontendFloatingPointLiteralsAndProfiles"},
		{"internal/cppfrontendtest/floating_point_library_test.go", "TestCPPFrontendFloatingPointLibrary"},
		{"internal/cppfrontendtest/floating_point_library_test.go", "TestCPPFrontendFloatingPointRejectsFastMath"},
	}
}

func connectCPPSourceFloatingPoint(rows []backendCapability) {
	const scope = "IEEE float32/float64 decimal literals, typed/inferred locals, aliases, direct parameters/results/defaults and synchronous callbacks; ordered arithmetic with rounding at each operation, unary signs, comparisons including NaN self-comparison, explicit integer-to-float and float-width conversion with controlled nearest overflow. Basic fixed-array/record copies and arithmetic writes, scalar executable printing and separately compiled native C++/C11 C ABI callers compose. Clang O0/O2 and GCC O2 outputs match handwritten Go by exact non-NaN bits and NaN classification; generated/compiler memory paths are checked with sanitizers and Valgrind."
	const remaining = "Source NaN/Infinity constants and hexadecimal literals, broader constant/runtime floating math/formatting/switch subjects, general aggregate equality, optimized rounding boundaries, target FP environment/freestanding contracts and cross-target execution evidence."
	for i := range rows {
		switch rows[i].ID {
		case "floating-point":
			rows[i].Status, rows[i].SourceStatus = syntaxPartial, syntaxPartial
			rows[i].Scope, rows[i].Remaining = scope, remaining
			rows[i].Implementation = []string{"frontend/cpp/floating_point.cpp", "frontend/cpp/scalar_types.cpp", "frontend/cpp/lexer.cpp", "frontend/cpp/parser.cpp", "frontend/cpp/check.cpp", "frontend/cpp/lower.cpp"}
			rows[i].Evidence = cppFloatingSourceEvidence()
		case "numeric-operations":
			rows[i].Scope += " " + scope
			rows[i].Remaining = "Complex operations, broader floating builtins and target floating-point environment contracts; general effect-bearing values."
			rows[i].Implementation = append(rows[i].Implementation, "frontend/cpp/floating_point.cpp")
			rows[i].Evidence = append(rows[i].Evidence, cppFloatingSourceEvidence()...)
		case "arrays", "aggregates", "direct-functions", "closures-function-values", "c-abi-exports", "named-types", "local-bindings":
			rows[i].Scope += " IEEE float32/float64 values also compose with checked aliases, basic fixed-array/record storage and arithmetic writes, typed functions/defaults/callbacks and scalar native/C ABI publication; unsupported floating operations remain explicit diagnostics."
			rows[i].Implementation = append(rows[i].Implementation, "frontend/cpp/floating_point.cpp")
			rows[i].Evidence = append(rows[i].Evidence, cppFloatingSourceEvidence()...)
		}
	}
}

func connectCPPBackendFloatingPoint(rows []backendCapability) {
	for i := range rows {
		if rows[i].ID != "floating-point" {
			continue
		}
		rows[i].Status = syntaxPartial
		// This column describes the retained Kinmokusei bridge, not Pomeranian.
		rows[i].SourceStatus = syntaxUnsupported
		rows[i].Scope = "Checked f32/f64 KIR values, finite decimal constants and exact C++ hexadecimal emission, IEEE arithmetic with per-operation rounding, non-reflexive NaN comparisons, integer-to-float/width conversions and scalar native/C ABI output. Independent C++ frontend programs and C11 callers match handwritten Go at Clang O0/O2 and GCC O2 with native memory checks. Retained Go output rejects floating KIR."
		rows[i].Remaining = "Retained Kinmokusei bridge connection, broader numeric builtins and constant folding, target FP/freestanding contracts and cross-target evidence."
		rows[i].Implementation = []string{"kir/floating_point.go", "kir/scalar_types.go", "kir/validate_expression.go", "kir/emit_cpp_expression.go", "kir/emit_cpp.go", "kir/cabi.go"}
		rows[i].Evidence = append([]backendEvidence{{"kir/floating_point_test.go", "TestFloatingPointConstants"}, {"kir/floating_point_test.go", "TestFloatingPointValidationAndEmission"}, {"kir/floating_point_test.go", "TestFloatingPointSelfComparisonIsNotReflexive"}}, cppFloatingSourceEvidence()...)
		rows[i].Scope += " Typed floating classification lowers directly to std::isfinite/isnan/isinf/signbit, with checked scalar input/result types and single operand evaluation."
		rows[i].Implementation = append(rows[i].Implementation, "kir/floating_classification.go")
		rows[i].Evidence = append(rows[i].Evidence, backendEvidence{"kir/floating_classification_test.go", "TestFloatingClassificationValidationAndEmission"})
		rows[i].Evidence = append(rows[i].Evidence, floatingClassificationSourceEvidence()...)
		rows[i].Scope += cppFloatingBitsScope
		rows[i].Implementation = append(rows[i].Implementation, "kir/bit_cast.go", "kir/layout_query.go", "kir/type_usage.go")
		rows[i].Evidence = append(rows[i].Evidence, backendEvidence{"kir/floating_bits_test.go", "TestFloatingBitCastMatrix"}, backendEvidence{"kir/floating_bits_test.go", "TestFloatingLayoutTypeOnlyProfile"})
		rows[i].Evidence = append(rows[i].Evidence, cppFloatingBitsEvidence()...)
		rows[i].Scope += cppFloatingIntegerScope
		rows[i].Implementation = append(rows[i].Implementation, "kir/floating_integer.go")
		rows[i].Evidence = append(rows[i].Evidence, backendEvidence{"kir/floating_integer_test.go", "TestFloatingIntegerValidationAndEmission"})
		rows[i].Evidence = append(rows[i].Evidence, cppFloatingIntegerEvidence()...)
		rows[i].Scope += cppFloatingMathScope
		rows[i].Implementation = append(rows[i].Implementation, "kir/floating_math.go", "kir/minmax.go")
		rows[i].Evidence = append(rows[i].Evidence, backendEvidence{"kir/floating_math_test.go", "TestFloatingMathValidationAndEmission"})
		rows[i].Evidence = append(rows[i].Evidence, cppFloatingMathEvidence()...)
		rows[i].Implementation = append(rows[i].Implementation, "kir/ownership_sequence.go", "kir/ownership_effects.go")
		rows[i].Evidence = append(rows[i].Evidence, backendEvidence{"kir/ownership_sequence_test.go", "TestFloatingMinMaxOwnershipSequencing"})
	}
}
