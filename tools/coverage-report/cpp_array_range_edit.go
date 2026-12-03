package main

func connectCPPSourceArrayRangeEdit(rows []backendCapability) {
	for i := range rows {
		switch rows[i].ID {
		case "arrays", "slices", "methods", "portable-generics", "cpp-freestanding":
		default:
			continue
		}
		rows[i].Scope += " toFilled and toCopiedWithin preserve the length and element type of a copyable fixed or owning array. Signed int64 endpoints are relative and clipped. Overlap, eager operand order, boolean proxy storage and nested owning copies are checked against handwritten C++; fixed numeric/boolean arrays use the freestanding array budget."
		rows[i].Implementation = append(rows[i].Implementation, "frontend/cpp/array_range_edit.cpp", "frontend/cpp/collection_methods.cpp", "frontend/cpp/check.cpp")
		rows[i].Evidence = append(rows[i].Evidence, backendEvidence{"internal/cppfrontendtest/array_range_edit_test.go", "TestCPPFrontendArrayRangeEdit"})
		if rows[i].ID == "cpp-freestanding" {
			rows[i].Evidence = append(rows[i].Evidence, backendEvidence{"internal/cppfrontendtest/array_range_edit_test.go", "TestCPPFrontendArrayRangeEditFreestanding"})
		}
	}
}
