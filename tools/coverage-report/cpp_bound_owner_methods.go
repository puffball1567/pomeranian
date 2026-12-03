package main

const cppBoundOwnerMethodsScope = " Scope-local const references to owning class methods move one whole receiver into private mutable storage and invoke the checked method directly with inferred NoConsume borrows. Immutable aliases share that storage; repeated calls preserve mutations without owner copying, reference counts or heap environments. Concrete owner arguments/results, copy-value generic specialization, defaults, rest packing, fresh/named field arguments and owning-array receivers retain ordinary checks. Source moves and live views remain checked; escaping, dynamic callback selection and ownership-bearing function-pointer ABI remain restricted."

func cppBoundOwnerMethodsEvidence() []backendEvidence {
	return []backendEvidence{
		{"internal/cppfrontendtest/bound_owner_methods_00_preflight_test.go", "TestCPPFrontendBoundOwnerMethodsPreflight"},
		{"internal/cppfrontendtest/bound_owner_methods_contracts_test.go", "TestCPPFrontendBoundOwnerMethodsContracts"},
		{"internal/cppfrontendtest/bound_owner_methods_test.go", "TestCPPFrontendBoundOwnerMethods"},
		{"internal/cppfrontendtest/bound_owner_methods_allocations_test.go", "TestCPPFrontendBoundOwnerMethodsAllocations"},
		{"internal/cppfrontendtest/bound_owner_methods_validation_test.go", "TestCPPFrontendBoundOwnerMethodsShapes"},
		{"internal/cppfrontendtest/bound_owner_methods_validation_test.go", "TestCPPFrontendBoundOwnerMethodsRejections"},
		{"internal/cppfrontendtest/bound_owner_methods_validation_test.go", "TestCPPFrontendBoundOwnerMethodsResources"},
		{"internal/cppfrontendtest/bound_owner_methods_validation_test.go", "TestCPPFrontendBoundOwnerMethodsCompilerMemory"},
		{"internal/cppfrontendtest/bound_owner_methods_cli_test.go", "TestCPPFrontendBoundOwnerMethodsCLI"},
	}
}
func connectCPPSourceBoundOwnerMethods(rows []backendCapability) {
	for i := range rows {
		switch rows[i].ID {
		case "classes", "methods", "named-types", "automatic-ownership", "closures-function-values", "direct-functions", "portable-generics", "aggregates":
		default:
			continue
		}
		rows[i].Scope += cppBoundOwnerMethodsScope
		rows[i].Implementation = append(rows[i].Implementation, "frontend/cpp/owning_bound_methods.cpp", "frontend/cpp/bound_methods.cpp", "frontend/cpp/callable_defaults.cpp", "frontend/cpp/capture_environments.cpp", "frontend/cpp/generic_bound_methods.cpp", "frontend/cpp/checking.hpp")
		rows[i].Evidence = append(rows[i].Evidence, cppBoundOwnerMethodsEvidence()...)
	}
}
