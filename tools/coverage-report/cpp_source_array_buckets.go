package main

func connectCPPSourceArrayBuckets(rows []backendCapability) {
	for i := range rows {
		switch rows[i].ID {
		case "arrays", "slices", "maps", "methods", "automatic-ownership", "portable-generics":
		default:
			continue
		}
		rows[i].Scope += " Array partition and groupBy visit fixed and owning inputs once in source order with typed, non-null callbacks and optional int64 indices. partition returns accepted and rejected arrays. groupBy returns a Map of stable groups using existing key types. The output owns its payloads, and private input elements can transfer into the groups."
		rows[i].Implementation = append(rows[i].Implementation, "frontend/cpp/array_buckets.cpp", "frontend/cpp/dynamic_algorithms.cpp")
		rows[i].Evidence = append(rows[i].Evidence, backendEvidence{"internal/cppfrontendtest/array_buckets_test.go", "TestCPPFrontendArrayBuckets"})
	}
}
