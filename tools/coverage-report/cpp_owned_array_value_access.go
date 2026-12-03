package main

func connectCPPSourceOwnedArrayValueAccess(rows []backendCapability) {
	for i := range rows {
		switch rows[i].ID {
		case "slices", "automatic-ownership", "borrowing-aliases", "aggregates", "named-types", "source-module-imports", "standard-library":
		default:
			continue
		}
		rows[i].Scope += " Owner arrays support payload indexOf/lastIndexOf/includes with optional int64 starts, global and method spellings, and explicit arrayBoxIndexOf/arrayBoxLastIndexOf/arrayBoxIncludes. Array.at and arrayBoxAt accept concrete fixed-width integer indices, count negative signed positions from the end and return independent {ok,value} payload copies; Array.read forwards to arrayBoxRead without relative negatives. Signed minima, uint64-max indices and empty arrays produce ordinary misses, with no owner transfer, element alias or algorithm workspace. Search equality follows existing value equality, including unequal NaNs and equal signed zero. Stable input remains read-only borrowed while needles/positions are prepared; temporary factory borrows end between staged operands, retaining transfer and outer alias checks. Integer probes require zero added allocations/releases and unchanged input values/capacity; string needles, payload snapshots/results and user factories keep ordinary costs."
		rows[i].Implementation = append(rows[i].Implementation, "frontend/cpp/owned_array_value_access.cpp", "frontend/cpp/owned_array_value_access.hpp", "frontend/cpp/owned_arrays.cpp", "frontend/cpp/check.cpp", "frontend/cpp/call_expressions.hpp")
		rows[i].Evidence = append(rows[i].Evidence,
			backendEvidence{"internal/cppfrontendtest/owned_array_value_access_test.go", "TestCPPFrontendOwnedArrayValueAccess"},
			backendEvidence{"internal/cppfrontendtest/owned_array_value_access_test.go", "TestCPPFrontendOwnedArrayValueAccessCanonicalIR"},
			backendEvidence{"internal/cppfrontendtest/owned_array_value_access_validation_test.go", "TestCPPFrontendOwnedArrayValueAccessShapes"},
			backendEvidence{"internal/cppfrontendtest/owned_array_value_access_validation_test.go", "TestCPPFrontendOwnedArrayValueAccessRejections"},
			backendEvidence{"internal/cppfrontendtest/owned_array_value_access_validation_test.go", "TestCPPFrontendOwnedArrayValueAccessCompilerMemory"},
			backendEvidence{"internal/cppfrontendtest/owned_array_value_access_allocations_test.go", "TestCPPFrontendOwnedArrayValueAccessAllocations"})
	}
}
