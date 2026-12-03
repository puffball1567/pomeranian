package main

const cppOptionalOwnerMethodsScope = " Optional invocation of declared owning methods and immutable bound identities lowers to checked direct calls whose results are discarded. Receiver/argument ordering, inferred NoConsume and concrete owner modes stay intact across defaults, generics, rest/spreads and fresh receivers. Returned Box/bounded/native owners are destroyed at the call statement; optional results remain unusable as values. Nullable function fields/getters retain their original null gate and suppress arguments. No ownership-bearing function-pointer ABI or runtime closure environment is introduced."

func cppOptionalOwnerMethodsEvidence() []backendEvidence {
	return []backendEvidence{
		{"internal/cppfrontendtest/optional_owner_methods_00_preflight_test.go", "TestCPPFrontendOptionalOwnerMethodsPreflight"},
		{"internal/cppfrontendtest/optional_owner_methods_contracts_test.go", "TestCPPFrontendOptionalOwnerMethodsContracts"},
		{"internal/cppfrontendtest/optional_owner_methods_test.go", "TestCPPFrontendOptionalOwnerMethods"},
		{"internal/cppfrontendtest/optional_owner_methods_allocations_test.go", "TestCPPFrontendOptionalOwnerMethodsAllocations"},
		{"internal/cppfrontendtest/optional_owner_methods_validation_test.go", "TestCPPFrontendOptionalOwnerMethodsShapes"},
		{"internal/cppfrontendtest/optional_owner_methods_validation_test.go", "TestCPPFrontendOptionalOwnerMethodsRejections"},
		{"internal/cppfrontendtest/optional_owner_methods_validation_test.go", "TestCPPFrontendOptionalOwnerMethodsResources"},
		{"internal/cppfrontendtest/optional_owner_methods_validation_test.go", "TestCPPFrontendOptionalOwnerMethodsCompilerMemory"},
		{"internal/cppfrontendtest/optional_owner_methods_cli_test.go", "TestCPPFrontendOptionalOwnerMethodsCLI"},
	}
}
func connectCPPSourceOptionalOwnerMethods(rows []backendCapability) {
	for i := range rows {
		switch rows[i].ID {
		case "classes", "methods", "named-types", "automatic-ownership", "closures-function-values", "direct-functions", "portable-generics", "aggregates":
		default:
			continue
		}
		rows[i].Scope += cppOptionalOwnerMethodsScope
		rows[i].Implementation = append(rows[i].Implementation, "frontend/cpp/owning_optional_calls.cpp", "frontend/cpp/optional_source_calls.cpp", "frontend/cpp/check.cpp", "frontend/cpp/lower.cpp", "frontend/cpp/call_expressions.hpp")
		rows[i].Evidence = append(rows[i].Evidence, cppOptionalOwnerMethodsEvidence()...)
	}
}
