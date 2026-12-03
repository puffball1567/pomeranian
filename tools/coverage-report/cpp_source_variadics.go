package main

func connectCPPSourceVariadics(rows []backendCapability) {
	for i := range rows {
		if rows[i].ID != "variadics" {
			continue
		}
		rows[i].Status, rows[i].SourceStatus = syntaxPartial, syntaxPartial
		rows[i].Scope = "Direct named functions collect homogeneous trailing values into a final owning Array<T> parameter. Calls accept zero or multiple values, mixed dynamic-array spreads, fixed leading arguments, rest forwarding, recursion, scalar/string element types, void calls and imported source-module functions. Argument order and independent array values are preserved through ordinary checked KIR calls. Type errors and 64-segment limits produce diagnostics. Handwritten Go variadic functions and a native scalar trace fixture supply independent result/order checks."
		rows[i].Remaining = "Generic-overloaded/member/constructor/arrow rest declarations, first-class rest function values, fixed-array or fixed-argument spread expansion, native variadic ABI/export transport, and bounded/freestanding rest storage."
		rows[i].Implementation = []string{"frontend/cpp/variadics.cpp", "frontend/cpp/parser.cpp", "frontend/cpp/check.cpp", "frontend/cpp/lower.cpp", "frontend/cpp/function_overloads.cpp"}
		rows[i].Evidence = []backendEvidence{
			{"internal/cppfrontendtest/variadics_test.go", "TestCPPFrontendVariadicsDifferential"},
			{"internal/cppfrontendtest/variadics_test.go", "TestCPPFrontendVariadicsRejections"},
			{"internal/cppfrontendtest/variadics_composition_test.go", "TestCPPFrontendVariadicsEvaluationOrder"},
			{"internal/cppfrontendtest/variadics_composition_test.go", "TestCPPFrontendVariadicsLimits"},
			{"internal/cppfrontendtest/variadics_composition_test.go", "TestCPPFrontendVariadicsCompilerMemory"},
		}
	}
}
