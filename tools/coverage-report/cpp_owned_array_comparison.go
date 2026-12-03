package main

func connectCPPSourceOwnedArrayComparison(rows []backendCapability) {
	for i := range rows {
		switch rows[i].ID {
		case "slices", "automatic-ownership", "borrowing-aliases", "aggregates", "named-types", "source-module-imports", "standard-library":
		default:
			continue
		}
		rows[i].Scope += " sameValues/startsWith/endsWith compare matching owner-array payloads through global/method forms and explicit arrayBoxEqual/arrayBoxStartsWith/arrayBoxEndsWith APIs. Both arrays are read-only borrowed and staged once; no owners, vector storage or string payloads are copied by the comparison loop. Empty candidates match prefixes/suffixes, full equality requires equal lengths, and all comparisons preserve IEEE NaN inequality even for self-comparison. Internal presence-checked boolean observations keep payload references private, also removing per-candidate string copies from owner-array indexOf/lastIndexOf/includes. Bound-string probes require zero comparison allocations/releases and at most one needle materialization per direct search independent of inspected length. Input factories, owning-record fields/temporaries, literal right arrays, overload forwarding and modules retain ownership/alias checks; moved receivers and conflicting preparation reject."
		rows[i].Implementation = append(rows[i].Implementation, "frontend/cpp/owned_array_comparison.cpp", "frontend/cpp/owned_array_comparison.hpp", "frontend/cpp/owned_arrays.cpp", "frontend/cpp/check.cpp", "frontend/cpp/collection_methods.cpp")
		rows[i].Evidence = append(rows[i].Evidence,
			backendEvidence{"internal/cppfrontendtest/owned_array_comparison_test.go", "TestCPPFrontendOwnedArrayComparison"},
			backendEvidence{"internal/cppfrontendtest/owned_array_comparison_test.go", "TestCPPFrontendOwnedArrayComparisonCanonicalIR"},
			backendEvidence{"internal/cppfrontendtest/owned_array_comparison_validation_test.go", "TestCPPFrontendOwnedArrayComparisonShapes"},
			backendEvidence{"internal/cppfrontendtest/owned_array_comparison_validation_test.go", "TestCPPFrontendOwnedArrayComparisonRejections"},
			backendEvidence{"internal/cppfrontendtest/owned_array_comparison_validation_test.go", "TestCPPFrontendOwnedArrayComparisonCompilerMemory"},
			backendEvidence{"internal/cppfrontendtest/owned_array_comparison_allocations_test.go", "TestCPPFrontendOwnedArrayComparisonAllocations"})
	}
}
