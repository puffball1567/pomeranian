package main

const cppNativeRvalueResultsScope = " Explicit mutable/const rvalue-result projections copy concrete scalars/enums or discard receiver-class references using exact native T&&/const T&& member signatures. Result reference kind is independent of receiver ref qualification: lvalue receivers retain borrow inference, rvalue receivers consume, and values are copied before destruction without source aliases. Clang discovery preserves result alias scope, checks reference kind and constness, and rejects volatile, wrong-type or omitted projections. Go/native C++ comparisons exercise all eleven scalar types, nominal enums, saved values after receiver mutation and release counters. Real std::optional<int64_t/uint64_t> mutable/const rvalue dereference, public CLI and separate C++/C ABI scalar exports are exercised without standard-library forwarding functions. General native reference variables, owning rvalue results and native-state precondition inference remain outside this projection profile."

func cppNativeRvalueResultsEvidence() []backendEvidence {
	return []backendEvidence{
		{"internal/cppfrontendtest/native_rvalue_results_test.go", "TestCPPFrontendNativeRvalueResults"},
		{"internal/cppfrontendtest/native_rvalue_results_integration_test.go", "TestCPPFrontendNativeRvalueResultCLI"},
		{"internal/cppfrontendtest/native_rvalue_results_library_test.go", "TestCPPFrontendNativeRvalueResultLibrary"},
		{"internal/cppfrontendtest/native_rvalue_results_stdlib_test.go", "TestCPPFrontendNativeRvalueResultStandardLibrary"},
		{"internal/cppfrontendtest/native_rvalue_results_validation_test.go", "TestCPPFrontendNativeRvalueResultRejections"},
		{"internal/cppfrontendtest/native_rvalue_results_validation_test.go", "TestCPPFrontendNativeRvalueResultDiscoveryGuards"},
	}
}
