package main

const cppBorrowedCallbackInferenceScope = " Direct owning class methods used by synchronous copy-value array algorithms infer closed type arguments from receiver, element, optional int64 index and reduction seed evidence. Required explicit prefixes, fallback defaults and constraints retain ordinary callback policy; completed default selections are materialized before private borrowed transport. Receiver identity and NoConsume contracts remain intact, without an escaping generic method ABI or a new KIR schema field. Symbolic caller specializations, unresolved result-only parameters and generic overload groups remain outside this profile."

func cppBorrowedCallbackInferenceEvidence() []backendEvidence {
	return []backendEvidence{
		{"internal/cppfrontendtest/borrowed_inference_00_preflight_test.go", "TestCPPFrontendBorrowedInferencePreflight"},
		{"internal/cppfrontendtest/borrowed_inference_contracts_test.go", "TestCPPFrontendBorrowedInferenceContracts"},
		{"internal/cppfrontendtest/borrowed_inference_test.go", "TestCPPFrontendBorrowedInference"},
		{"internal/cppfrontendtest/borrowed_inference_allocations_test.go", "TestCPPFrontendBorrowedInferenceAllocations"},
		{"internal/cppfrontendtest/borrowed_inference_validation_test.go", "TestCPPFrontendBorrowedInferenceShapes"},
		{"internal/cppfrontendtest/borrowed_inference_validation_test.go", "TestCPPFrontendBorrowedInferenceRejections"},
		{"internal/cppfrontendtest/borrowed_inference_validation_test.go", "TestCPPFrontendBorrowedInferenceCompilerMemory"},
		{"internal/cppfrontendtest/borrowed_inference_cli_test.go", "TestCPPFrontendBorrowedInferenceCLI"},
	}
}

func connectCPPSourceBorrowedCallbackInference(rows []backendCapability) {
	for i := range rows {
		switch rows[i].ID {
		case "arrays", "slices", "classes", "methods", "named-types", "automatic-ownership", "closures-function-values", "direct-functions", "portable-generics", "aggregates":
		default:
			continue
		}
		rows[i].Scope += cppBorrowedCallbackInferenceScope
		rows[i].Implementation = append(rows[i].Implementation, "frontend/cpp/array_callback_inference.cpp", "frontend/cpp/array_callback_specialization.cpp", "frontend/cpp/array_method_callbacks.cpp")
		rows[i].Evidence = append(rows[i].Evidence, cppBorrowedCallbackInferenceEvidence()...)
	}
}
