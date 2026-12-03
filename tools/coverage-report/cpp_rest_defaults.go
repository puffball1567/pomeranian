package main

const cppRestDefaultsScope = " Concrete named rest functions accept trailing defaulted fixed parameters. Positional fixed-suffix omission selects a private ordinary-call adapter that evaluates missing defaults once in declaration order, allows earlier-parameter dependencies, supplies an empty rest Array and keeps definition-site module visibility. Fully supplied fixed parameters skip their defaults and accept ordered mixed rest spreads. Scalar/string families, contextual narrow literals, whole-record parameter patterns, callbacks, recursive forwarding, void-arrow/guard calls, automatic local-owner borrow/consume, source-module imports and private scalar C++/C exports compose with existing checked KIR. Twelve scalar/string families have ten complete-array observations per input against handwritten Go default-selection/variadic references. Spread cannot fill or skip fixed slots; untyped generic literals, native ellipsis, first-class rest values and bounded allocation remain unsupported."

func connectCPPRestDefaults(rows []backendCapability, source bool) {
	for i := range rows {
		if rows[i].ID != "direct-functions" && !(source && rows[i].ID == "variadics") {
			continue
		}
		rows[i].Scope += cppRestDefaultsScope
		rows[i].Implementation = append(rows[i].Implementation, "frontend/cpp/default_parameters.cpp", "frontend/cpp/variadics.cpp", "frontend/cpp/check.cpp")
		rows[i].Evidence = append(rows[i].Evidence, backendEvidence{"internal/cppfrontendtest/rest_defaults_test.go", "TestCPPFrontendRestDefaults"})
	}
}
