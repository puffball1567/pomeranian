package main

const cppBorrowedArrayCallbacksScope = " Fifteen non-sorting synchronous copy-value fixed/dynamic array algorithm families accept saved owning methods and local arrows borrowing their retained receivers: map/filter/flatMap, folds, predicates, indexed searches, find/fallback searches and forEach. Stable direct member callbacks, closed saved generic bindings, ordinary value-prefix/multiple receiver environments and nested algorithms use statically selected borrowed-array KIR targets rather than an owner-bearing function-pointer ABI. Input/environment/seed evaluation is ordered; final liveness, readonly/mutable alias checks and mutation inference retain receiver identity without heap closure storage. Owner/reference-bearing element/result environments and escaping callable values remain separate boundaries."

func cppBorrowedArrayCallbacksEvidence() []backendEvidence {
	return []backendEvidence{
		{"internal/cppfrontendtest/borrowed_array_callbacks_00_preflight_test.go", "TestCPPFrontendBorrowedArrayCallbacksPreflight"},
		{"internal/cppfrontendtest/borrowed_array_callbacks_contracts_test.go", "TestCPPFrontendBorrowedArrayCallbacksContracts"},
		{"internal/cppfrontendtest/borrowed_array_callbacks_matrix_test.go", "TestCPPFrontendBorrowedArrayCallbacks"},
		{"internal/cppfrontendtest/borrowed_array_callbacks_orders_test.go", "TestCPPFrontendBorrowedArrayCallbacksOrder"},
		{"internal/cppfrontendtest/borrowed_array_callbacks_orders_test.go", "TestCPPFrontendBorrowedArrayCallbacksDynamicOrder"},
		{"internal/cppfrontendtest/borrowed_array_callbacks_allocations_test.go", "TestCPPFrontendBorrowedArrayCallbacksAllocations"},
		{"internal/cppfrontendtest/borrowed_array_callbacks_validation_test.go", "TestCPPFrontendBorrowedArrayCallbacksShapes"},
		{"internal/cppfrontendtest/borrowed_array_callbacks_validation_test.go", "TestCPPFrontendBorrowedArrayCallbacksRejections"},
		{"internal/cppfrontendtest/borrowed_array_callbacks_validation_test.go", "TestCPPFrontendBorrowedArrayCallbacksPromoted"},
		{"internal/cppfrontendtest/borrowed_array_callbacks_validation_test.go", "TestCPPFrontendBorrowedArrayCallbacksCompilerMemory"},
		{"internal/cppfrontendtest/borrowed_array_callbacks_cli_test.go", "TestCPPFrontendBorrowedArrayCallbacksCLI"},
	}
}
func connectCPPSourceBorrowedArrayCallbacks(rows []backendCapability) {
	for i := range rows {
		switch rows[i].ID {
		case "arrays", "slices", "classes", "methods", "named-types", "automatic-ownership", "closures-function-values", "direct-functions", "portable-generics", "aggregates":
		default:
			continue
		}
		rows[i].Scope += cppBorrowedArrayCallbacksScope
		rows[i].Implementation = append(rows[i].Implementation, "frontend/cpp/borrowed_array_callbacks.cpp", "frontend/cpp/capture_lower.cpp")
		rows[i].Evidence = append(rows[i].Evidence, cppBorrowedArrayCallbacksEvidence()...)
	}
}
