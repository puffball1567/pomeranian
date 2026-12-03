package main

const cppOwnerCallScope = " Direct non-generic owning instance calls with a stable named receiver and fully supplied concrete copy-value and fresh owner arguments materialize their values left to right before borrowing the receiver. KIR snapshotArguments preserves this ordering through transport and emission, including receiver-derived reads, nested mutating calls and independent string/aggregate/callable copies. Final ownership flow rechecks receiver liveness; named owner arguments, generic signatures and unstable receivers retain ordinary call rules. Const/getter mutation, receiver consumption during argument evaluation and conflicts inside unstaged enclosing expressions still reject."

func cppOwnerCallEvidence() []backendEvidence {
	return []backendEvidence{
		{"internal/cppfrontendtest/owner_call_00_preflight_test.go", "TestCPPFrontendOwnerCallPreflight"},
		{"internal/cppfrontendtest/owner_call_00_preflight_test.go", "TestCPPFrontendOwnerCallContracts"},
		{"internal/cppfrontendtest/owner_call_test.go", "TestCPPFrontendOwnerCallSnapshots"},
		{"internal/cppfrontendtest/owner_call_allocations_test.go", "TestCPPFrontendOwnerCallAllocations"},
		{"internal/cppfrontendtest/owner_call_validation_test.go", "TestCPPFrontendOwnerCallShapes"},
		{"internal/cppfrontendtest/owner_call_validation_test.go", "TestCPPFrontendOwnerCallRejections"},
		{"internal/cppfrontendtest/owner_call_validation_test.go", "TestCPPFrontendOwnerCallCompilerMemory"},
	}
}
func connectCPPSourceOwnerCalls(rows []backendCapability) {
	for i := range rows {
		switch rows[i].ID {
		case "classes", "named-types", "aggregates", "automatic-ownership":
		default:
			continue
		}
		rows[i].Scope += cppOwnerCallScope
		rows[i].Implementation = append(rows[i].Implementation, "frontend/cpp/owned_method_calls.cpp", "frontend/cpp/owned_method_calls.hpp", "frontend/cpp/check.cpp", "frontend/cpp/lower.cpp", "frontend/cpp/syntax.hpp")
		rows[i].Evidence = append(rows[i].Evidence, cppOwnerCallEvidence()...)
	}
}
