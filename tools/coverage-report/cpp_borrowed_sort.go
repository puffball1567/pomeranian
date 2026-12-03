package main

const cppBorrowedSortScope = " Borrowed-receiver callbacks also reach fixed/dynamic toSorted comparators and toSortedBy key selectors. Existing bounded merge schedules safely admit stateful/contradictory comparators without passing them to std::sort; key callbacks execute once in original-index order and only cached total-order keys enter sorting. Stable direct member methods, saved/closed generic methods, immutable value-prefix and multiple receiver environments, nested algorithms and completed input borrows retain checked NoConsume storage. All four signed comparator widths and ten ordinary total-order key types have executable evidence. Receiver copying, reference counts and heap closure environments are not introduced; owner-bearing elements/results and escaping callable ABI remain outside this profile."

func cppBorrowedSortEvidence() []backendEvidence {
	return []backendEvidence{
		{"internal/cppfrontendtest/borrowed_sort_00_preflight_test.go", "TestCPPFrontendBorrowedSortPreflight"},
		{"internal/cppfrontendtest/borrowed_sort_contracts_test.go", "TestCPPFrontendBorrowedSortContracts"},
		{"internal/cppfrontendtest/borrowed_sort_test.go", "TestCPPFrontendBorrowedSort"},
		{"internal/cppfrontendtest/borrowed_sort_widths_test.go", "TestCPPFrontendBorrowedSortWidths"},
		{"internal/cppfrontendtest/borrowed_sort_allocations_test.go", "TestCPPFrontendBorrowedSortAllocations"},
		{"internal/cppfrontendtest/borrowed_sort_validation_test.go", "TestCPPFrontendBorrowedSortShapes"},
		{"internal/cppfrontendtest/borrowed_sort_validation_test.go", "TestCPPFrontendBorrowedSortRejections"},
		{"internal/cppfrontendtest/borrowed_sort_validation_test.go", "TestCPPFrontendBorrowedSortCompilerMemory"},
		{"internal/cppfrontendtest/borrowed_sort_cli_test.go", "TestCPPFrontendBorrowedSortCLI"},
	}
}
func connectCPPSourceBorrowedSort(rows []backendCapability) {
	for i := range rows {
		switch rows[i].ID {
		case "arrays", "slices", "methods", "named-types", "automatic-ownership", "closures-function-values", "direct-functions", "portable-generics", "aggregates":
		default:
			continue
		}
		rows[i].Scope += cppBorrowedSortScope
		rows[i].Implementation = append(rows[i].Implementation, "frontend/cpp/borrowed_array_callbacks.cpp", "frontend/cpp/array_method_callbacks.cpp")
		rows[i].Evidence = append(rows[i].Evidence, cppBorrowedSortEvidence()...)
	}
}
