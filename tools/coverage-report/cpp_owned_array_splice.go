package main

func connectCPPSourceOwnedArraySplice(rows []backendCapability) {
	for i := range rows {
		switch rows[i].ID {
		case "slices", "automatic-ownership", "borrowing-aliases", "aggregates", "named-types", "source-module-imports", "standard-library":
		default:
			continue
		}
		rows[i].Scope += " Owner-array splice(start[, deleteCount[, ...Box<T>]]) and arrayBoxSplice mutably borrow the receiver, stage positions and consume inserted owners once in source order, and return {ok, removed:Array<Box<T>>}. A relative/clipped start and nonnegative clipped count select removed owners; omitted count removes the tail. Original, inserted and removed identities survive without Box/string payload clones. Removed owners occupy one result buffer; reserved insertion/no-op adds no storage, and source growth reserves once. Erase/append/rotate performs linear handle work for multiple insertions. Container-size overflow leaves the receiver unchanged and automatically destroys prepared insertions; hosted allocation failure retains the ordinary profile. Duplicate/moved/borrowed insertions, held-receiver mutation and outer aliases retain ownership checks."
		rows[i].Implementation = append(rows[i].Implementation, "frontend/cpp/owned_array_splice.cpp", "frontend/cpp/owned_array_splice.hpp", "frontend/cpp/check.cpp")
		rows[i].Evidence = append(rows[i].Evidence,
			backendEvidence{"internal/cppfrontendtest/owned_array_splice_test.go", "TestCPPFrontendOwnedArraySplice"},
			backendEvidence{"internal/cppfrontendtest/owned_array_splice_test.go", "TestCPPFrontendOwnedArraySpliceCanonicalIR"},
			backendEvidence{"internal/cppfrontendtest/owned_array_splice_validation_test.go", "TestCPPFrontendOwnedArraySpliceShapes"},
			backendEvidence{"internal/cppfrontendtest/owned_array_splice_validation_test.go", "TestCPPFrontendOwnedArraySpliceRejections"},
			backendEvidence{"internal/cppfrontendtest/owned_array_splice_validation_test.go", "TestCPPFrontendOwnedArraySpliceCompilerMemory"},
			backendEvidence{"internal/cppfrontendtest/owned_array_splice_allocations_test.go", "TestCPPFrontendOwnedArraySpliceAllocations"})
	}
}
