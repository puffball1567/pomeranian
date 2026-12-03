package main

const cppGuardedCallsScope = " Statement-only ternary and boolean &&/|| guarded calls, including expression-bodied void arrows and loop/condition actions, normalize to existing checked if/discard KIR. Conditions evaluate once with lazy reached calls; discarded branch result types need not unify, but every branch is checked and conditions remain boolean. Existing owner-consume joins, borrow/capture restrictions, caught errors and deferred cleanup apply. Value-position expressions, arbitrary non-call expression statements and escaping closures are not extended."

func connectCPPGuardedCalls(rows []backendCapability, source bool) {
	for i := range rows {
		switch rows[i].ID {
		case "direct-functions", "blocks-conditionals", "closures-function-values":
			rows[i].Scope += cppGuardedCallsScope
			if source {
				rows[i].Implementation = append(rows[i].Implementation, "frontend/cpp/call_statement_lower.cpp", "frontend/cpp/parser.cpp")
			} else {
				rows[i].Implementation = append(rows[i].Implementation, "frontend/cpp/call_statement_lower.cpp", "kir/validate_statements.go", "kir/emit_cpp_statement.go")
			}
			rows[i].Evidence = append(rows[i].Evidence, backendEvidence{"internal/cppfrontendtest/guarded_calls_test.go", "TestCPPFrontendGuardedCalls"})
		}
	}
}
