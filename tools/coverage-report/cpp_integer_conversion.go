package main

const cppIntegerConversionScope = " tryInteger<To> now accepts fixed-width integer inputs as well as its existing floating inputs; integer conversions check mathematical representability before casting and return zero on failure. saturatingInteger<To> clamps integer inputs to destination bounds without an intermediate narrowing cast. All eight source/destination integer types and independently integer-constrained From/To parameters are connected, with exact KIR source typing, single input evaluation, aliases, callbacks, containers and nominal value fields. Separate C++ client/C ABI wrappers and an audited nonallocating core are exercised; checked results retain explicit record budgets. Ordinary wrapping casts and existing floating conversion semantics remain unchanged. Saturating floating inputs, bool/aggregate types and insufficient generic constraints remain rejected."

func connectCPPSourceIntegerConversion(rows []backendCapability) {
	for i := range rows {
		switch rows[i].ID {
		case "numeric-operations", "portable-generics", "aggregates", "direct-functions", "closures-function-values", "cpp-freestanding", "c-abi-exports":
		default:
			continue
		}
		rows[i].Scope += cppIntegerConversionScope
		rows[i].Implementation = append(rows[i].Implementation, "frontend/cpp/integer_conversion.cpp", "frontend/cpp/check.cpp", "frontend/cpp/parser.cpp", "frontend/cpp/call_expressions.hpp")
		if rows[i].ID == "cpp-freestanding" {
			rows[i].Implementation = append(rows[i].Implementation, "internal/sourcecompiler/freestanding.go")
		}
		rows[i].Evidence = append(rows[i].Evidence, backendEvidence{"internal/cppfrontendtest/integer_conversion_test.go", "TestCPPFrontendIntegerConversion"})
		if rows[i].ID == "numeric-operations" || rows[i].ID == "portable-generics" {
			rows[i].Scope += " The `value as T` syntax uses the same numeric KIR conversion and fixed-width behavior as `T(value)`. Handwritten C++ covers narrowing, widening, floating rounding, aliases, constrained parameters, precedence and single evaluation."
			rows[i].Evidence = append(rows[i].Evidence, backendEvidence{"internal/cppfrontendtest/as_cast_test.go", "TestCPPFrontendAsCastDifferential"})
		}
	}
}
