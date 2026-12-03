package main

func connectCPPSourceOwnedArrayPredicates(rows []backendCapability) {
	for i := range rows {
		switch rows[i].ID {
		case "slices", "automatic-ownership", "borrowing-aliases", "aggregates", "named-types", "source-module-imports", "standard-library":
		default:
			continue
		}
		rows[i].Scope += " Owner-array extractIf/removeIf methods and arrayBoxExtractIf/arrayBoxRemoveIf builtins mutably borrow storage and evaluate a proven non-null payload/index predicate once per original position. extractIf stably transfers matching owners into an independent result and keeps nonmatches in place; removeIf destroys matches and returns their count. Original/selected/surviving identities and source capacity are preserved. Extraction lazily reserves the remaining upper bound on its first match; no matches allocate no result buffer. Integer predicates/compaction add no allocation, while independent string payload snapshots and value captures retain ordinary copy costs. Input/callable/captures are staged before mutation, with receiver-view and consume-order checks. Generic/bound/saved callbacks, records/temporaries, source modules, loops and direct result arguments retain automatic cleanup."
		rows[i].Implementation = append(rows[i].Implementation, "frontend/cpp/owned_array_callbacks.cpp", "frontend/cpp/owned_arrays.cpp", "frontend/cpp/collection_methods.cpp")
		rows[i].Evidence = append(rows[i].Evidence,
			backendEvidence{"internal/cppfrontendtest/owned_array_predicates_test.go", "TestCPPFrontendOwnedArrayPredicates"},
			backendEvidence{"internal/cppfrontendtest/owned_array_predicates_test.go", "TestCPPFrontendOwnedArrayPredicatesCanonicalIR"},
			backendEvidence{"internal/cppfrontendtest/owned_array_predicates_validation_test.go", "TestCPPFrontendOwnedArrayPredicatesShapes"},
			backendEvidence{"internal/cppfrontendtest/owned_array_predicates_validation_test.go", "TestCPPFrontendOwnedArrayPredicatesRejections"},
			backendEvidence{"internal/cppfrontendtest/owned_array_predicates_validation_test.go", "TestCPPFrontendOwnedArrayPredicatesCompilerMemory"},
			backendEvidence{"internal/cppfrontendtest/owned_array_predicates_allocations_test.go", "TestCPPFrontendOwnedArrayPredicatesAllocations"})
	}
}
