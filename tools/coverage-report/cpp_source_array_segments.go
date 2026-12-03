package main

func connectCPPSourceArraySegments(rows []backendCapability) {
	for i := range rows {
		switch rows[i].ID {
		case "arrays", "slices", "methods", "portable-generics", "automatic-ownership":
		default:
			continue
		}
		rows[i].Scope += " Fixed and owning arrays support checked chunks and windows with typed positive widths and optional window steps. The outputs own their rows and preserve element order. Bounds are compared before narrowing, and stable inputs can be borrowed while the output is built."
		rows[i].Implementation = append(rows[i].Implementation, "frontend/cpp/array_segments.cpp", "frontend/cpp/collection_methods.cpp")
		rows[i].Evidence = append(rows[i].Evidence, backendEvidence{"internal/cppfrontendtest/array_segments_test.go", "TestCPPFrontendArraySegments"})
	}
}
