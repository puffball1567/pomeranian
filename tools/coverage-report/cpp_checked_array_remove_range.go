package main

func connectCPPSourceCheckedArrayRemoveRange(rows []backendCapability) {
	for i := range rows {
		switch rows[i].ID {
		case "slices", "methods", "automatic-ownership", "portable-generics":
		default:
			continue
		}
		rows[i].Scope += " Array extractRange and eraseRange accept independently typed integer starts and counts, including generic integer parameters. Both preserve order and return checked owning values. A zero count at a valid position succeeds. extractRange returns the removed span and remainder, while eraseRange builds only the remainder. Eligible self-assignments reuse the receiver's storage."
		rows[i].Implementation = append(rows[i].Implementation, "frontend/cpp/dynamic_remove_range.cpp", "frontend/cpp/collection_methods.cpp")
		rows[i].Evidence = append(rows[i].Evidence, backendEvidence{"internal/cppfrontendtest/checked_array_remove_range_test.go", "TestCPPFrontendCheckedArrayRemoveRange"})
	}
}
