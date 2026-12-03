package main

func connectCPPSourceMultipleResults(rows []backendCapability) {
	for i := range rows {
		if rows[i].ID != "multiple-results" {
			continue
		}
		rows[i].Status, rows[i].SourceStatus = syntaxPartial, syntaxPartial
		rows[i].Scope = "Functions may return heterogeneous positional tuple types written `[T1, T2, ...]`, construct matching tuple literals, destructure results into local bindings, or read a compile-time position. Tuples lower to ordered positional fields in the existing checked structural-record KIR representation; destructuring snapshots the call result once. Tuple positions are limited to 64, and source tuples compile to ordinary C++ value returns."
		rows[i].Remaining = "Named multi-results, variadic result arity, dynamic-position indexing, formal generic tuple aliases and native public tuple ABI."
		rows[i].Implementation = []string{"frontend/cpp/parser.cpp", "frontend/cpp/check.cpp", "frontend/cpp/arrays.cpp", "frontend/cpp/records.cpp"}
		rows[i].Evidence = []backendEvidence{
			{"internal/cppfrontendtest/multiple_results_test.go", "TestCPPFrontendMultipleResultsDifferential"},
			{"internal/cppfrontendtest/multiple_results_test.go", "TestCPPFrontendMultipleResultsRejections"},
		}
	}
}
