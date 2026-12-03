package main

const cppNativeConsumingArgumentsScope = " Native class value, rvalue-reference and const-rvalue-reference arguments consume source bindings through free/static functions, constructors, factories and members. Discovery and KIR share one native passing-mode ownership mapping. Native adapters forward existing wrapper storage as an rvalue reference and preserve the underlying C++ move and destruction semantics without an extra wrapper move. Owning source parameters and consuming receiver behavior remain unchanged. Move-only unique_ptr payloads, returned resources, inferred forwarding, writable reinitialization and branch exits have complete Go/C++ value/lifetime and native move-cost checks. General source references, retained native borrows, volatile arguments, scalar rvalue references and public owner ABI remain separate work."

func cppNativeConsumingArgumentsEvidence() []backendEvidence {
	return []backendEvidence{
		{"internal/cppfrontendtest/native_consuming_arguments_test.go", "TestCPPFrontendNativeConsumingArguments"},
		{"internal/cppfrontendtest/native_consuming_arguments_validation_test.go", "TestCPPFrontendNativeConsumingArgumentRejections"},
		{"internal/cppfrontendtest/native_consuming_arguments_validation_test.go", "TestCPPFrontendNativeConsumingArgumentDiscovery"},
		{"internal/cppfrontendtest/native_consuming_arguments_validation_test.go", "TestCPPFrontendNativeConsumingArgumentSignatureGuards"},
		{"internal/cppfrontendtest/native_consuming_arguments_composition_test.go", "TestCPPFrontendNativeConsumingArgumentCompositions"},
		{"internal/cppfrontendtest/native_consuming_arguments_composition_test.go", "TestCPPFrontendNativeConsumingArgumentCLI"},
		{"internal/cppfrontendtest/native_consuming_arguments_cost_test.go", "TestCPPFrontendNativeConsumingArgumentCosts"},
		{"internal/cppfrontendtest/native_consuming_arguments_memory_test.go", "TestCPPFrontendNativeConsumingCompilerMemory"},
	}
}
func connectCPPSourceNativeConsumingArguments(rows []backendCapability) {
	for i := range rows {
		switch rows[i].ID {
		case "cpp-foreign-functions", "cpp-foreign-objects", "automatic-ownership", "borrowing-aliases", "returns":
		default:
			continue
		}
		rows[i].Scope += cppNativeConsumingArgumentsScope
		rows[i].Evidence = append(rows[i].Evidence, cppNativeConsumingArgumentsEvidence()...)
	}
}
