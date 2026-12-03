package main

const cppGenericLayoutScope = " Numeric-constrained type-only sizeOf/alignOf queries support recursive fixed arrays and structural records; offsetOf supports nested record paths involving multiple type parameters. Frontend constraint tags normalize before KIR transport, whose function-aware validator independently requires numeric/boolean leaves. Target C++ computes padding/alignment after substitution; constexpr local type aliases protect offsetof macro arguments containing template commas. No runtime operands, allocations or lifetime exemptions are added."

func connectCPPGenericLayout(rows []backendCapability, source bool) {
	for i := range rows {
		switch rows[i].ID {
		case "portable-generics", "arrays", "aggregates":
		case "cpp-low-level-memory":
			if !source {
				continue
			}
		default:
			continue
		}
		rows[i].Scope += cppGenericLayoutScope
		if source {
			rows[i].Scope += " A 100-pair ten-type native matrix plus ten narrower-constraint forwarders checks twenty separate observations per case against handwritten Go on the shared nonempty value ABI, with empty-object size/alignment positivity checked separately. Three defaults/callback results, dependent assertions, module re-exports and twenty compiler inputs are covered. Unconstrained/ordered/comparable layouts, symbolic-width bit casts/byte conversions and unsupported leaf types reject normally; foreign ABI and cross-target evidence remain separate work."
			rows[i].Implementation = append(rows[i].Implementation, "frontend/cpp/layout_queries.cpp", "frontend/cpp/check.cpp", "frontend/cpp/lower.cpp")
			rows[i].Evidence = append(rows[i].Evidence, backendEvidence{"internal/cppfrontendtest/generic_layout_test.go", "TestCPPFrontendGenericLayout"})
		} else {
			rows[i].Implementation = append(rows[i].Implementation, "kir/layout_query.go", "kir/validate_expression.go")
			rows[i].Evidence = append(rows[i].Evidence, backendEvidence{"kir/generic_layout_test.go", "TestGenericLayoutConstraintsAndTransport"})
		}
	}
}
