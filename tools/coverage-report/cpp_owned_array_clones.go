package main

func connectCPPSourceOwnedArrayClones(rows []backendCapability) {
	for i := range rows {
		switch rows[i].ID {
		case "slices", "automatic-ownership", "borrowing-aliases", "aggregates", "named-types", "source-module-imports", "standard-library":
		default:
			continue
		}
		rows[i].Scope += " Owner-array clone/cloneRange/toValues and their arrayBox builtins read-only borrow the source and return independent storage. clone and clipped cloneRange explicitly copy each payload into a fresh Box; toValues returns ordinary copyable payload snapshots. Source owners/capacity remain intact, empty ranges allocate no result storage, and receiver/endpoints are staged once in source order with held-input mutation/consume checks. Strings retain their explicit deep-copy costs; automatic cleanup applies to all results."
		rows[i].Implementation = append(rows[i].Implementation, "frontend/cpp/owned_array_clones.cpp", "frontend/cpp/owned_arrays.cpp", "frontend/cpp/collection_methods.cpp")
		for _, name := range []string{"TestCPPFrontendOwnedArrayClones", "TestCPPFrontendOwnedArrayClonesCanonicalIR"} {
			rows[i].Evidence = append(rows[i].Evidence, backendEvidence{"internal/cppfrontendtest/owned_array_clones_test.go", name})
		}
		for _, name := range []string{"TestCPPFrontendOwnedArrayClonesShapes", "TestCPPFrontendOwnedArrayClonesRejections", "TestCPPFrontendOwnedArrayClonesCompilerMemory"} {
			rows[i].Evidence = append(rows[i].Evidence, backendEvidence{"internal/cppfrontendtest/owned_array_clones_validation_test.go", name})
		}
		rows[i].Evidence = append(rows[i].Evidence, backendEvidence{"internal/cppfrontendtest/owned_array_clones_allocations_test.go", "TestCPPFrontendOwnedArrayClonesAllocations"})
	}
}
