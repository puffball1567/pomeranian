package main

func connectCPPSourceBorrows(rows []backendCapability) {
	for i := range rows {
		if rows[i].ID != "borrowing-aliases" {
			continue
		}
		rows[i].Status, rows[i].SourceStatus = syntaxPartial, syntaxPartial
		rows[i].Scope = "Call-scoped read-only and mutable borrows of hosted scalar Box owners. boxWrite updates existing storage; parameter modes propagate to a fixed point through direct calls and recursion, with consumption taking precedence. const owner bindings retain read-only metadata in KIR. Conflicting mutable/read/consume aliases, temporary mutable receivers, borrowed-owner escape and use after transfer are rejected before C++ output. The builtin completes RHS read borrows before replacement; other same-owner call operands must be sequenced in separate statements. Native T& calls, import forwarding, private library use, all nine scalar payloads and automatic cleanup are exercised against handwritten Go and memory checks."
		rows[i].Remaining = "Mutable owner-record/array projections, escaping reference values and general lifetime inference, native resources, mutable owner callbacks, conditional operand/backedge ownership and public borrow ABI. Lexical read-only Ref declarations are tracked separately under pointers-nullability."
		rows[i].Implementation = []string{"frontend/cpp/owned_values.cpp", "frontend/cpp/check.cpp", "frontend/cpp/lower.cpp", "frontend/cpp/call_expressions.hpp"}
		rows[i].Evidence = []backendEvidence{
			{"internal/cppfrontendtest/owned_borrows_test.go", "TestCPPFrontendOwnedBorrowsDifferential"},
			{"internal/cppfrontendtest/owned_borrows_test.go", "TestCPPFrontendOwnedBorrowsPayloadWidths"},
			{"internal/cppfrontendtest/owned_borrows_validation_test.go", "TestCPPFrontendOwnedBorrowsRejections"},
			{"internal/cppfrontendtest/owned_borrows_validation_test.go", "TestCPPFrontendOwnedBorrowsCompilerMemory"},
			{"internal/cppfrontendtest/owned_borrows_integration_test.go", "TestCPPFrontendOwnedBorrowsModules"},
			{"internal/cppfrontendtest/owned_borrows_integration_test.go", "TestCPPFrontendOwnedBorrowsLibrary"},
			{"internal/cppfrontendtest/owned_borrows_integration_test.go", "TestCPPFrontendOwnedBorrowsEvaluationOrder"},
		}
	}
}
