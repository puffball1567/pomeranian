package main

func connectCPPSourceOwnedArraySort(rows []backendCapability) {
	for i := range rows {
		switch rows[i].ID {
		case "slices", "automatic-ownership", "borrowing-aliases", "aggregates", "named-types", "source-module-imports", "closures-function-values":
		default:
			continue
		}
		rows[i].Scope += " arrayBoxSort stably orders existing owners with a nonthrowing signed-result payload comparator; arrayBoxSortBy caches a total-order key once per original element/index, then stably reorders handles in the original vector. Both infer mutable borrowing, preserve Box identity/capacity and clone no owner or payload for permutation. Bounded index-run merging guarantees progress even for inconsistent comparator results, rather than passing arbitrary callbacks to std::sort. Key types include fixed integers, boolean, string and guarded native enums; float keys require an explicit total-order representation. Independent copyable captures, inferred generic/overloaded callbacks, method receivers, non-null fallbacks, record fields, temporary receivers and modules reuse the synchronous callback checks. Sort uses two temporary index buffers and an additional key buffer when needed, not a new owner vector; empty/singleton inputs avoid index buffers."
		rows[i].Implementation = append(rows[i].Implementation, "frontend/cpp/owned_arrays.cpp", "frontend/cpp/owned_array_callbacks.cpp", "frontend/cpp/array_callback_inference.cpp", "frontend/cpp/array_callback_overloads.cpp", "frontend/cpp/call_expressions.hpp")
		rows[i].Evidence = append(rows[i].Evidence,
			backendEvidence{"internal/cppfrontendtest/owned_array_sort_test.go", "TestCPPFrontendOwnedArraySort"},
			backendEvidence{"internal/cppfrontendtest/owned_array_sort_validation_test.go", "TestCPPFrontendOwnedArraySortShapes"},
			backendEvidence{"internal/cppfrontendtest/owned_array_sort_validation_test.go", "TestCPPFrontendOwnedArraySortRejections"},
			backendEvidence{"internal/cppfrontendtest/owned_array_sort_validation_test.go", "TestCPPFrontendOwnedArraySortCompilerMemory"},
			backendEvidence{"internal/cppfrontendtest/owned_array_sort_allocations_test.go", "TestCPPFrontendOwnedArraySortAllocations"})
	}
}
