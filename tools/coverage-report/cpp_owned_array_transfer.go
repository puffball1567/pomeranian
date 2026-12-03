package main

func connectCPPSourceOwnedArrayTransfer(rows []backendCapability) {
	for i := range rows {
		switch rows[i].ID {
		case "slices", "automatic-ownership", "borrowing-aliases", "aggregates", "named-types", "source-module-imports":
		default:
			continue
		}
		rows[i].Scope += " arrayBoxTransfer/arrayBoxTransferAll move existing Box owners between matching vectors, with source capacity retained; arrayBoxExchange swaps owners between or within vectors. Both receivers infer mutable borrowing. Guarded intrinsic receiver aliases are checked locally: same-vector transfers return false, while exchange remains defined; ordinary function-call exclusivity and outstanding-observation checks remain intact. arrayBoxReserve and read-only arrayBoxCapacity support checked buffer preparation without cloning payloads or changing array lengths. Prepared operations add no allocation; growth only needs vector buffers."
		rows[i].Implementation = append(rows[i].Implementation, "frontend/cpp/owned_arrays.cpp", "frontend/cpp/owned_array_transfer.cpp", "frontend/cpp/owned_array_transfer.hpp", "frontend/cpp/owned_array_storage.cpp", "frontend/cpp/owned_array_storage.hpp", "frontend/cpp/call_expressions.hpp")
		rows[i].Evidence = append(rows[i].Evidence,
			backendEvidence{"internal/cppfrontendtest/owned_array_cross_test.go", "TestCPPFrontendOwnedArrayTransfer"},
			backendEvidence{"internal/cppfrontendtest/owned_array_cross_validation_test.go", "TestCPPFrontendOwnedArrayTransferShapes"},
			backendEvidence{"internal/cppfrontendtest/owned_array_cross_validation_test.go", "TestCPPFrontendOwnedArrayTransferRejections"},
			backendEvidence{"internal/cppfrontendtest/owned_array_cross_validation_test.go", "TestCPPFrontendOwnedArrayTransferCompilerMemory"},
			backendEvidence{"internal/cppfrontendtest/owned_array_cross_allocations_test.go", "TestCPPFrontendOwnedArrayTransferAllocations"})
	}
}
