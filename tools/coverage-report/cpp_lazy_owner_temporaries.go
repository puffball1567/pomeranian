package main

const cppLazyOwnerTemporaryScope = " Copy-value conditionals and boolean short circuit additionally accept Box constructors, owner-returning factories and selected whole owners as checked call arguments; Box reads can observe those temporary values directly. Calls may borrow or consume supported owning records, including fresh record literals and factories. Existing parameter modes, selected-source move joins, live-reference/const checks, unordered aliases and stable mutable receivers remain mandatory. Nine Box payload families, factory traces and zero/one/two-slot bounded call paths compose. Native full-expression lifetime retains temporary borrowed pool handles across a boolean operand chain; selected if guards finish before their branch and subsequent statements reuse released slots. Partial field extraction, conditional references, generic owner specialization and temporary mutable receivers remain rejected. Direct read-only pool observations are connected by a separate expansion."

func connectCPPSourceLazyOwnerTemporaries(rows []backendCapability) {
	for i := range rows {
		switch rows[i].ID {
		case "automatic-ownership", "borrowing-aliases", "blocks-conditionals", "direct-functions", "returns", "aggregates", "closures-function-values", "cpp-bounded-memory", "c-abi-exports", "local-bindings":
		default:
			continue
		}
		rows[i].Scope += cppLazyOwnerTemporaryScope
		rows[i].Implementation = append(rows[i].Implementation, "frontend/cpp/check.cpp", "frontend/cpp/lower.cpp", "frontend/cpp/owned_values.cpp", "frontend/cpp/bounded_boxes.cpp")
		rows[i].Evidence = append(rows[i].Evidence, backendEvidence{"internal/cppfrontendtest/lazy_owner_temporaries_test.go", "TestCPPFrontendLazyOwnerTemporaries"})
	}
}
