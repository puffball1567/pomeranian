package main

func connectCPPSourceOwnedArrayRanges(rows []backendCapability) {
	for i := range rows {
		switch rows[i].ID {
		case "slices", "automatic-ownership", "borrowing-aliases", "aggregates", "named-types", "source-module-imports", "standard-library":
		default:
			continue
		}
		rows[i].Scope += " Owner-array fill/copyWithin/reverse methods and explicit arrayBoxFill/arrayBoxCopyWithin/arrayBoxReverse APIs mutate borrowed Array<Box<T>> storage and return an int64 position count. Signed relative offsets clip safely including int64 extremes; overlapping copies preserve source values. Fill/copy update payloads without replacing Box identities; reversal permutes owners. Arguments are staged left to right, allowing completed scalar observations while rejecting mutation or consumption of the held receiver. Numeric mutations and string self-copy/reversal allocate no storage; ordinary string payload copies retain their normal cost."
		rows[i].Implementation = append(rows[i].Implementation, "frontend/cpp/owned_array_ranges.cpp", "frontend/cpp/owned_array_ranges.hpp")
		rows[i].Evidence = append(rows[i].Evidence,
			backendEvidence{"internal/cppfrontendtest/owned_array_ranges_test.go", "TestCPPFrontendOwnedArrayRanges"},
			backendEvidence{"internal/cppfrontendtest/owned_array_ranges_test.go", "TestCPPFrontendOwnedArrayRangesCanonicalIR"},
			backendEvidence{"internal/cppfrontendtest/owned_array_ranges_validation_test.go", "TestCPPFrontendOwnedArrayRangesShapes"},
			backendEvidence{"internal/cppfrontendtest/owned_array_ranges_validation_test.go", "TestCPPFrontendOwnedArrayRangesRejections"},
			backendEvidence{"internal/cppfrontendtest/owned_array_ranges_validation_test.go", "TestCPPFrontendOwnedArrayRangesCompilerMemory"},
			backendEvidence{"internal/cppfrontendtest/owned_array_ranges_allocations_test.go", "TestCPPFrontendOwnedArrayRangesAllocations"})
	}
}
