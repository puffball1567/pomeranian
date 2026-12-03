package main

func connectCPPSourceMapSelection(rows []backendCapability) {
	for i := range rows {
		switch rows[i].ID {
		case "maps", "methods", "portable-generics":
		default:
			continue
		}
		rows[i].Scope += " Map pick/omit use fixed or owning arrays of the exact key type and return independent Maps. Tests against handwritten C++ cover duplicate and absent keys, empty lists, byte-string keys, nested owning values, constrained integer keys, and receiver/key evaluation order."
		rows[i].Implementation = append(rows[i].Implementation, "frontend/cpp/map_selection.cpp", "frontend/cpp/collection_methods.cpp", "frontend/cpp/check.cpp")
		rows[i].Evidence = append(rows[i].Evidence, backendEvidence{"internal/cppfrontendtest/map_selection_test.go", "TestCPPFrontendMapSelection"})
	}
}
