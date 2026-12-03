package main

func connectCPPSourceOwnedArrayInsertion(rows []backendCapability) {
	for i := range rows {
		switch rows[i].ID {
		case "slices", "automatic-ownership", "borrowing-aliases", "aggregates", "named-types", "source-module-imports":
		default:
			continue
		}
		rows[i].Scope += " arrayBoxPush and arrayBoxInsert mutably borrow the retained array and consume an incoming matching Box on both success and failure; insert accepts the checked end position and releases the incoming owner on invalid positions. arrayBoxTransferRange appends a checked source interval, preserving both survivor orders and buffers without payload cloning. Negative/overflowing positions or counts fail before mutation; empty distinct ranges succeed without allocation, while identical-vector ranges fail. Ownership modes forward through functions and source modules; receiver-dependent scalar indices, record fields, temporary receivers and loop growth are connected."
		rows[i].Implementation = append(rows[i].Implementation, "frontend/cpp/owned_array_insert.cpp", "frontend/cpp/owned_array_insert.hpp", "frontend/cpp/owned_array_transfer.cpp")
		rows[i].Evidence = append(rows[i].Evidence,
			backendEvidence{"internal/cppfrontendtest/owned_array_insert_test.go", "TestCPPFrontendOwnedArrayInsertion"},
			backendEvidence{"internal/cppfrontendtest/owned_array_insert_validation_test.go", "TestCPPFrontendOwnedArrayInsertionShapes"},
			backendEvidence{"internal/cppfrontendtest/owned_array_insert_validation_test.go", "TestCPPFrontendOwnedArrayInsertionRejections"},
			backendEvidence{"internal/cppfrontendtest/owned_array_insert_validation_test.go", "TestCPPFrontendOwnedArrayInsertionCompilerMemory"},
			backendEvidence{"internal/cppfrontendtest/owned_array_insert_allocations_test.go", "TestCPPFrontendOwnedArrayInsertionAllocations"})
	}
}
