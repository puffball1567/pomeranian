package main

const cppNativeReferenceResultsScope = " Explicit native instance-result projections copy const/mutable lvalue scalar or enum references within the adapter, or discard mutable/const receiver-class references under a void source signature. Exact member pointers retain native reference result types and receiver qualifiers; until-copy/until-discard promises are mandatory. Copies complete before consuming receivers die, and no source alias or lifetime extension is introduced. Declaration discovery keeps projections opt-in, preserves alias scope and rejects incompatible type/constness/lifetime combinations. Handwritten Go/native C++ comparisons include scalar/enum/floating bits, independent snapshots, consumed-owner reads, fluent updates and automatic resource release. Direct std::optional scalar reference copies and std::bitset fluent updates use real standard signatures without forwarding functions. Escaping references, pointer/view/owning copies and unverified external preconditions remain separate boundaries." + cppNativeRvalueResultsScope + cppNativeFreeReferenceResultsScope

func cppNativeReferenceResultsEvidence() []backendEvidence {
	return append([]backendEvidence{
		{"internal/cppfrontendtest/native_reference_results_test.go", "TestCPPFrontendNativeReferenceResults"},
		{"internal/cppfrontendtest/native_reference_results_integration_test.go", "TestCPPFrontendNativeReferenceResultCLI"},
		{"internal/cppfrontendtest/native_reference_results_integration_test.go", "TestCPPFrontendNativeReferenceResultLibrary"},
		{"internal/cppfrontendtest/native_reference_results_stdlib_test.go", "TestCPPFrontendNativeReferenceResultStandardLibrary"},
		{"internal/cppfrontendtest/native_reference_results_validation_test.go", "TestCPPFrontendNativeReferenceResultRejections"},
		{"internal/cppfrontendtest/native_reference_results_validation_test.go", "TestCPPFrontendNativeReferenceResultDiscoveryGuards"},
	}, append(cppNativeRvalueResultsEvidence(), cppNativeFreeReferenceResultsEvidence()...)...)
}
