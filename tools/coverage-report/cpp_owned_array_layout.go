package main

func connectCPPSourceOwnedArrayLayout(rows []backendCapability) {
	for i := range rows {
		switch rows[i].ID {
		case "slices", "automatic-ownership", "borrowing-aliases", "aggregates", "named-types", "source-module-imports":
		default:
			continue
		}
		rows[i].Scope += " Array<Box<T>> additionally supports checked arrayBoxSwap/arrayBoxMove, prefix-only arrayBoxTruncate and arrayBoxClear with an exact removed-element count. These operations infer mutable borrowing through calls, record fields and modules. Swap/move preserve element owners without allocation or release; truncate/clear release only removed owners and retain vector capacity. Invalid indices/lengths leave storage unchanged; empty and same-position cases are explicit. Scalar payloads retain all existing concrete type limits."
		rows[i].Implementation = append(rows[i].Implementation, "frontend/cpp/owned_arrays.cpp", "frontend/cpp/owned_array_layout.cpp", "frontend/cpp/owned_array_layout.hpp", "frontend/cpp/call_expressions.hpp")
		rows[i].Evidence = append(rows[i].Evidence,
			backendEvidence{"internal/cppfrontendtest/owned_array_layout_test.go", "TestCPPFrontendOwnedArrayLayout"},
			backendEvidence{"internal/cppfrontendtest/owned_array_layout_validation_test.go", "TestCPPFrontendOwnedArrayLayoutShapes"},
			backendEvidence{"internal/cppfrontendtest/owned_array_layout_validation_test.go", "TestCPPFrontendOwnedArrayLayoutRejections"},
			backendEvidence{"internal/cppfrontendtest/owned_array_layout_validation_test.go", "TestCPPFrontendOwnedArrayLayoutCompilerMemory"},
			backendEvidence{"internal/cppfrontendtest/owned_array_layout_allocations_test.go", "TestCPPFrontendOwnedArrayLayoutAllocations"})
	}
}
