package main

const cppGenericConversionScope = " Function-aware numeric conversions admit integer-constrained source/target parameters with fixed-width wrapping and concrete float32/float64 targets from number/integer/floating-constrained sources. tryInteger accepts independently integer/signedInteger/unsignedInteger-constrained targets and floating-constrained inputs; finite/range checks precede the native cast and failures return ok=false with a zero value. Integer-to-float conversion resolves nearest-even rounding in integer bits before exact significand conversion and power-of-two scaling, avoiding intermediate binary64 rounding. Floating-capable declarations retain IEEE profile guards, while integer-only conversions avoid them. Insufficient constraints, ordinary floating-to-integer casts, malformed result layouts and unrelated metadata reject. Discarded numeric-parameter results require a numeric constraint; unconstrained ownership cases remain rejected. No new opcode, runtime type dictionary, boxed numeric value or ownership exemption is added."

func connectCPPGenericConversions(rows []backendCapability, source bool) {
	for i := range rows {
		switch rows[i].ID {
		case "portable-generics", "numeric-operations", "floating-point":
		default:
			continue
		}
		rows[i].Scope += cppGenericConversionScope
		if source {
			rows[i].Scope += " A 2,276-group matrix compares sixteen checked float/integer type pairs, sixty-four integer conversion pairs and twenty numeric-to-float pairs with handwritten Go, including default types, concrete callbacks, fixed arrays and re-exports. Type-parameter constructor expressions/statements normalize their KIR targets; zero/one/two-argument callable values with the same name retain ordinary value lookup. Exact rational arithmetic independently determines truncation and range acceptance; NaN float outputs compare by classification and other bits match exactly. Sixteen reached/unreached trace rows check conversion operands and a generic cast actual as 12345 once, including ordinary conversion failures. Generic record declarations and dependent array extents remain separate work."
			rows[i].Implementation = append(rows[i].Implementation, "frontend/cpp/numeric_conversion.cpp", "frontend/cpp/floating_integer.cpp", "frontend/cpp/check.cpp", "frontend/cpp/parser.cpp", "frontend/cpp/lower.cpp", "frontend/cpp/call_expressions.hpp")
			rows[i].Evidence = append(rows[i].Evidence, backendEvidence{"internal/cppfrontendtest/generic_conversions_test.go", "TestCPPFrontendGenericConversions"})
		} else {
			rows[i].Implementation = append(rows[i].Implementation, "kir/numeric_conversion.go", "kir/floating_integer.go", "kir/integer_float.go", "kir/floating_point.go", "kir/validate_expression.go", "kir/validate_statements.go")
			rows[i].Evidence = append(rows[i].Evidence, backendEvidence{"kir/generic_conversions_test.go", "TestGenericConversionContextsAndTransport"})
		}
	}
}
