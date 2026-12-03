package main

func connectCPPSourceCheckedArrayReplaceRange(rows []backendCapability) {
	for i := range rows {
		switch rows[i].ID {
		case "slices", "methods", "automatic-ownership", "portable-generics":
		default:
			continue
		}
		rows[i].Scope += " Array replaceRange and exchangeRange accept a checked position and count plus a fixed or owning replacement segment, including an empty segment. Exchange also returns the removed elements. Range edits preserve source-order evaluation and independent values, and same-length replacements leave the suffix in place."
		rows[i].Implementation = append(rows[i].Implementation, "frontend/cpp/dynamic_replace_range.cpp", "frontend/cpp/collection_methods.cpp")
		rows[i].Evidence = append(rows[i].Evidence, backendEvidence{"internal/cppfrontendtest/checked_array_replace_range_test.go", "TestCPPFrontendCheckedArrayReplaceRange"})
	}
}
