package main

func connectCPPSourceMapEdit(rows []backendCapability) {
	for i := range rows {
		switch rows[i].ID {
		case "maps", "methods", "portable-generics", "multiple-results":
		default:
			continue
		}
		rows[i].Scope += " Map take returns the checked removed value and remaining table. Map clear returns an empty table of the same type. Both preserve the receiver and evaluate all operands once. Handwritten C++ comparisons cover missing keys, nested values, integer key boundaries and source-order effects."
		rows[i].Implementation = append(rows[i].Implementation, "frontend/cpp/maps.cpp", "frontend/cpp/collection_methods.cpp", "frontend/cpp/check.cpp")
		rows[i].Evidence = append(rows[i].Evidence, backendEvidence{"internal/cppfrontendtest/map_edit_test.go", "TestCPPFrontendMapEdit"})
	}
}
