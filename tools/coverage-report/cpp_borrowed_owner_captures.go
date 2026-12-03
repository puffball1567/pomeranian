package main

const cppBorrowedOwnerCapturesScope = " Scope-local arrows can recapture owning bound methods and nested immutable wrappers through NoConsume receiver environment parameters. Aliases of one receiver share one slot; repeated calls observe the same state without owner clones, reference counts or heap environments. Ordinary, parenthesized, immediate and optional calls retain defaults, generic bindings, rest/spreads and concrete owner argument/results. Escaping and array-callback transport remain rejected; no public ownership-bearing function-pointer ABI is introduced."

func cppBorrowedOwnerCapturesEvidence() []backendEvidence {
	return []backendEvidence{
		{"internal/cppfrontendtest/borrowed_owner_captures_00_preflight_test.go", "TestCPPFrontendBorrowedOwnerCapturesPreflight"},
		{"internal/cppfrontendtest/borrowed_owner_captures_contracts_test.go", "TestCPPFrontendBorrowedOwnerCapturesContracts"},
		{"internal/cppfrontendtest/borrowed_owner_captures_test.go", "TestCPPFrontendBorrowedOwnerCaptures"},
		{"internal/cppfrontendtest/borrowed_owner_captures_allocations_test.go", "TestCPPFrontendBorrowedOwnerCapturesAllocations"},
		{"internal/cppfrontendtest/borrowed_owner_captures_validation_test.go", "TestCPPFrontendBorrowedOwnerCapturesShapes"},
		{"internal/cppfrontendtest/borrowed_owner_captures_validation_test.go", "TestCPPFrontendBorrowedOwnerCapturesRejections"},
		{"internal/cppfrontendtest/borrowed_owner_captures_validation_test.go", "TestCPPFrontendBorrowedOwnerCapturesResources"},
		{"internal/cppfrontendtest/borrowed_owner_captures_validation_test.go", "TestCPPFrontendBorrowedOwnerCapturesCompilerMemory"},
		{"internal/cppfrontendtest/borrowed_owner_captures_cli_test.go", "TestCPPFrontendBorrowedOwnerCapturesCLI"},
	}
}
func connectCPPSourceBorrowedOwnerCaptures(rows []backendCapability) {
	for i := range rows {
		switch rows[i].ID {
		case "classes", "methods", "named-types", "automatic-ownership", "closures-function-values", "direct-functions", "portable-generics", "aggregates":
		default:
			continue
		}
		rows[i].Scope += cppBorrowedOwnerCapturesScope
		rows[i].Implementation = append(rows[i].Implementation, "frontend/cpp/borrowed_captures.cpp", "frontend/cpp/capture_environments.cpp", "frontend/cpp/capture_lower.cpp", "frontend/cpp/bound_methods.cpp", "frontend/cpp/syntax.hpp", "frontend/cpp/checking.hpp", "frontend/cpp/check.cpp", "frontend/cpp/lower.cpp")
		rows[i].Evidence = append(rows[i].Evidence, cppBorrowedOwnerCapturesEvidence()...)
	}
}
