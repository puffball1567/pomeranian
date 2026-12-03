package main

const cppNativeFreeReferenceResultsScope = " Native free/static owner-argument functions project mutable/const lvalue or rvalue scalar/enum references into independent source values. Explicit until-copy and nonescaping C++ contracts retain exact native function-pointer signatures; borrowed, mutable and consuming arguments preserve inference and automatic release. Clang discovery checks result aliases, reference kind, overload signatures, public/static access and owner argument categories; free receiver-discard projections and unselected reference results reject. Ownerless value/reference boundaries have a separate profile. Go/native C++ comparisons cover all scalar widths, enum identity, multiple owners, borrowed aliases, stable external storage, consumed arguments and heap resource counters. Real std::get index specializations over std::tuple preserve all four reference categories without forwarding functions. CLI, separate C++ library/client and selected scalar C ABI calls are exercised. Escaping native references and promises invalidated inside an external callee remain outside this copy boundary."

func cppNativeFreeReferenceResultsEvidence() []backendEvidence {
	return []backendEvidence{
		{"internal/cppfrontendtest/native_free_reference_results_test.go", "TestCPPFrontendNativeFreeReferenceResults"},
		{"internal/cppfrontendtest/native_free_reference_results_integration_test.go", "TestCPPFrontendNativeFreeReferenceResultCLI"},
		{"internal/cppfrontendtest/native_free_reference_results_library_test.go", "TestCPPFrontendNativeFreeReferenceResultLibrary"},
		{"internal/cppfrontendtest/native_free_reference_results_stdlib_test.go", "TestCPPFrontendNativeFreeReferenceResultStandardLibrary"},
		{"internal/cppfrontendtest/native_free_reference_results_validation_test.go", "TestCPPFrontendNativeFreeReferenceResultRejections"},
		{"internal/cppfrontendtest/native_free_reference_results_validation_test.go", "TestCPPFrontendNativeFreeReferenceResultDiscoveryGuards"},
	}
}
