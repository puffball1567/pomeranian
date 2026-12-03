package main

func connectCPPSourceCheckedArrayInsert(rows []backendCapability) {
	for i := range rows {
		switch rows[i].ID {
		case "slices", "methods", "portable-generics", "automatic-ownership":
		default:
			continue
		}
		rows[i].Scope += " Array insertAt and arrayInsertAt accept one to 64 ordered items and a typed index from zero through the length. The checked result owns its contents. Invalid positions keep the input contents, and all operands evaluate once on both paths. Eligible self-assignments reuse the receiver's storage."
		rows[i].Scope += " Array insertAllAt and arrayInsertAllAt accept a fixed or owning segment of the same element type, including an empty segment. A stable segment is borrowed through insertion, and a private temporary can transfer its elements. Repeated receiver/segment inputs retain independent storage."
		rows[i].Implementation = append(rows[i].Implementation, "frontend/cpp/dynamic_insert.cpp", "frontend/cpp/collection_methods.cpp")
		rows[i].Evidence = append(rows[i].Evidence, backendEvidence{"internal/cppfrontendtest/checked_array_insert_test.go", "TestCPPFrontendCheckedArrayInsert"})
		rows[i].Evidence = append(rows[i].Evidence, backendEvidence{"internal/cppfrontendtest/checked_array_insert_test.go", "TestCPPFrontendCheckedArrayInsertAll"})
	}
}
