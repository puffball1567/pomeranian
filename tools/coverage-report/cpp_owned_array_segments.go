package main

func connectCPPSourceOwnedArraySegments(rows []backendCapability) {
	for i := range rows {
		switch rows[i].ID {
		case "slices", "automatic-ownership", "borrowing-aliases", "aggregates", "named-types", "source-module-imports", "standard-library":
		default:
			continue
		}
		rows[i].Scope += " Owner-array extract/erase/rotateAt methods and arrayBoxExtractRange/arrayBoxEraseRange/arrayBoxRotateAt builtins mutably borrow Array<Box<T>> storage using clipped relative int64 positions. Extraction moves the selected Box owners into an independently owned result buffer; erasure destroys only selected owners; rotation rearranges existing owners around a clipped pivot. Source capacity is retained, payload/Box identities move without cloning, and receiver/value preparation follows the existing ordered mutation and alias checks. Nonempty extraction requires one result vector allocation; empty extraction, erase and rotation allocate no new storage. Owning-record fields/temporaries, source modules, loops and whole-array self-rebinding retain automatic cleanup."
		rows[i].Implementation = append(rows[i].Implementation, "frontend/cpp/owned_array_segments.cpp", "frontend/cpp/owned_array_segments.hpp")
		rows[i].Evidence = append(rows[i].Evidence,
			backendEvidence{"internal/cppfrontendtest/owned_array_segments_test.go", "TestCPPFrontendOwnedArraySegments"},
			backendEvidence{"internal/cppfrontendtest/owned_array_segments_test.go", "TestCPPFrontendOwnedArraySegmentsCanonicalIR"},
			backendEvidence{"internal/cppfrontendtest/owned_array_segments_validation_test.go", "TestCPPFrontendOwnedArraySegmentsShapes"},
			backendEvidence{"internal/cppfrontendtest/owned_array_segments_validation_test.go", "TestCPPFrontendOwnedArraySegmentsRejections"},
			backendEvidence{"internal/cppfrontendtest/owned_array_segments_validation_test.go", "TestCPPFrontendOwnedArraySegmentsCompilerMemory"},
			backendEvidence{"internal/cppfrontendtest/owned_array_segments_allocations_test.go", "TestCPPFrontendOwnedArraySegmentsAllocations"})
	}
}
