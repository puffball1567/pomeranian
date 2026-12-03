package main

const cppNativeReceiversScope = " Native instance contracts preserve unqualified, &, const &, && and const && member-pointer identity. Lvalue-qualified calls retain read-only/exclusive borrowing; either rvalue-qualified call consumes its inline language owner, including through inferred forwarding helpers. Clang discovery extracts receiver qualifiers and accepts an explicit qualifier selector for overload groups. Scalar const-reference arguments remain independent nonescaping snapshots. Moves and destruction use the existing owner without an extra allocation, clone or reference count. General source references, raw pointers, reference-valued native results, volatile members and native exceptions remain separate work."

func connectCPPSourceNativeReceivers(rows []backendCapability) {
	for i := range rows {
		if rows[i].ID != "cpp-foreign-objects" && rows[i].ID != "automatic-ownership" {
			continue
		}
		rows[i].Scope += cppNativeReceiversScope
		rows[i].Evidence = append(rows[i].Evidence,
			backendEvidence{"internal/cppfrontendtest/native_receivers_test.go", "TestCPPFrontendNativeReceiverQualifiers"},
			backendEvidence{"internal/cppfrontendtest/native_receivers_validation_test.go", "TestCPPFrontendNativeReceiverRejections"},
			backendEvidence{"internal/cppfrontendtest/native_receivers_validation_test.go", "TestCPPFrontendNativeReceiverDiscovery"},
			backendEvidence{"internal/cppfrontendtest/native_receivers_validation_test.go", "TestCPPFrontendNativeReceiverSignatureGuards"},
			backendEvidence{"internal/cppfrontendtest/native_receivers_composition_test.go", "TestCPPFrontendNativeReceiverCompositions"},
			backendEvidence{"internal/cppfrontendtest/native_receivers_composition_test.go", "TestCPPFrontendNativeReceiverCLI"},
			backendEvidence{"internal/cppfrontendtest/native_receivers_allocations_test.go", "TestCPPFrontendNativeReceiverAllocations"})
	}
}
