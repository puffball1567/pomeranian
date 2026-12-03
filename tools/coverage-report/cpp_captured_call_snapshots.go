package main

const cppCapturedCallSnapshotsScope = " Calls through local borrowed-receiver wrappers snapshot independent value arguments before their final receiver borrows, including nested calls on the same state. Multiple receivers and receiver slots following ordinary immutable captures retain separate stable storage and one final alias check. Defaults, closed generics, rest packs, optional invocation, named owners and temporary/stable owning fields preserve their contracts. Moves during argument evaluation, readonly roots and conflicting final aliases remain rejected; no receiver clone or heap closure environment is added."

func cppCapturedCallSnapshotsEvidence() []backendEvidence {
	return []backendEvidence{
		{"internal/cppfrontendtest/captured_call_snapshots_00_preflight_test.go", "TestCPPFrontendCapturedCallSnapshotsPreflight"},
		{"internal/cppfrontendtest/captured_call_snapshots_contracts_test.go", "TestCPPFrontendCapturedCallSnapshotsContracts"},
		{"internal/cppfrontendtest/captured_call_snapshots_test.go", "TestCPPFrontendCapturedCallSnapshots"},
		{"internal/cppfrontendtest/captured_call_snapshots_allocations_test.go", "TestCPPFrontendCapturedCallSnapshotsAllocations"},
		{"internal/cppfrontendtest/captured_call_snapshots_validation_test.go", "TestCPPFrontendCapturedCallSnapshotsShapes"},
		{"internal/cppfrontendtest/captured_call_snapshots_validation_test.go", "TestCPPFrontendCapturedCallSnapshotsRejections"},
		{"internal/cppfrontendtest/captured_call_snapshots_validation_test.go", "TestCPPFrontendCapturedCallSnapshotsResources"},
		{"internal/cppfrontendtest/captured_call_snapshots_validation_test.go", "TestCPPFrontendCapturedCallSnapshotsCompilerMemory"},
		{"internal/cppfrontendtest/captured_call_snapshots_cli_test.go", "TestCPPFrontendCapturedCallSnapshotsCLI"},
	}
}
func connectCPPSourceCapturedCallSnapshots(rows []backendCapability) {
	for i := range rows {
		switch rows[i].ID {
		case "classes", "methods", "named-types", "automatic-ownership", "closures-function-values", "direct-functions", "portable-generics", "aggregates":
		default:
			continue
		}
		rows[i].Scope += cppCapturedCallSnapshotsScope
		rows[i].Implementation = append(rows[i].Implementation, "frontend/cpp/borrowed_call_snapshots.cpp", "frontend/cpp/owned_method_calls.cpp", "frontend/cpp/check.cpp")
		rows[i].Evidence = append(rows[i].Evidence, cppCapturedCallSnapshotsEvidence()...)
	}
}
