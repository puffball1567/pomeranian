package main

func connectCPPSourceOwnedArrays(rows []backendCapability) {
	for i := range rows {
		switch rows[i].ID {
		case "slices", "automatic-ownership", "borrowing-aliases", "aggregates", "named-types", "source-module-imports":
		default:
			continue
		}
		rows[i].Scope += " Concrete Array<Box<T>> values hold fixed-width integer, boolean and binary32/binary64 owners in move-only C++ vector storage. Construction, append, concat, reversal, slicing and whole-variable/function transfers move ownership without cloning Box payloads. len borrows; arrayBoxRead returns an independent checked scalar; arrayBoxWrite and arrayBoxReplace infer mutable borrowing and return a checked boolean. Replacement consumes the incoming Box on both success and failure, with automatic cleanup. arrayBoxPop, arrayBoxShift and arrayBoxRemove mutably borrow the same array, return checked scalar payloads and automatically release exactly the removed owner; empty/out-of-range extraction leaves the array unchanged. These extractions preserve vector capacity without new allocations. Array owners compose with direct record fields, temporary field borrows, lazy selection and restored loop backedges. Concrete Box-bearing source type aliases can be exported, re-exported and imported without publishing a native ABI. Copyable arrays retain their independent-copy semantics. Named-record partial moves, general owner payloads/nested move-only containers, escaping element views and owner-aware callback signatures remain separate implementation work."
		rows[i].Implementation = append(rows[i].Implementation, "frontend/cpp/owned_arrays.cpp", "frontend/cpp/owned_arrays.hpp", "frontend/cpp/dynamic_arrays.cpp", "frontend/cpp/owned_values.cpp", "frontend/cpp/arrays.cpp", "frontend/cpp/check.cpp", "frontend/cpp/lower.cpp", "frontend/cpp/call_expressions.hpp", "frontend/cpp/source_type_exports.cpp")
		rows[i].Evidence = append(rows[i].Evidence,
			backendEvidence{"internal/cppfrontendtest/owned_arrays_test.go", "TestCPPFrontendOwnedArrays"},
			backendEvidence{"internal/cppfrontendtest/owned_arrays_validation_test.go", "TestCPPFrontendOwnedArrayShapes"},
			backendEvidence{"internal/cppfrontendtest/owned_arrays_validation_test.go", "TestCPPFrontendOwnedArrayRejections"},
			backendEvidence{"internal/cppfrontendtest/owned_arrays_validation_test.go", "TestCPPFrontendOwnedArrayCompilerMemory"},
			backendEvidence{"internal/cppfrontendtest/owned_arrays_integration_test.go", "TestCPPFrontendOwnedArrayModules"},
			backendEvidence{"internal/cppfrontendtest/owned_arrays_integration_test.go", "TestCPPFrontendOwnedArrayAllocations"},
			backendEvidence{"internal/cppfrontendtest/owned_array_extract_test.go", "TestCPPFrontendOwnedArrayExtraction"},
			backendEvidence{"internal/cppfrontendtest/owned_array_extract_validation_test.go", "TestCPPFrontendOwnedArrayExtractionShapes"},
			backendEvidence{"internal/cppfrontendtest/owned_array_extract_validation_test.go", "TestCPPFrontendOwnedArrayExtractionRejections"},
			backendEvidence{"internal/cppfrontendtest/owned_array_extract_validation_test.go", "TestCPPFrontendOwnedArrayExtractionCompilerMemory"},
			backendEvidence{"internal/cppfrontendtest/owned_array_extract_allocations_test.go", "TestCPPFrontendOwnedArrayExtractionAllocations"})
	}
}
