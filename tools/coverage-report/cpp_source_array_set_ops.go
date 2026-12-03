package main

func connectCPPSourceArraySetOperations(rows []backendCapability) {
	for i := range rows {
		switch rows[i].ID {
		case "arrays", "slices", "methods", "portable-generics", "automatic-ownership":
		default:
			continue
		}
		rows[i].Scope += " Fixed and owning arrays support distinct, union, intersection and difference with exact Map key element types. DistinctBy keeps the first copyable payload for each key from a proved non-null callback. Results follow first occurrence order. Stable inputs can be borrowed, and computed inputs can transfer private payloads."
		rows[i].Implementation = append(rows[i].Implementation, "frontend/cpp/array_set_ops.cpp", "frontend/cpp/array_buckets.cpp")
		rows[i].Evidence = append(rows[i].Evidence, backendEvidence{"internal/cppfrontendtest/array_set_ops_test.go", "TestCPPFrontendArraySetOperations"})
	}
}
