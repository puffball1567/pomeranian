package main

const cppGenericOwnerMethodsScope = " Owning instance argument snapshots also admit closed generic value instantiations with concrete declared resource slots. Explicit/inferred/defaulted type arguments, retained-receiver default adapters, copied aggregate/container/callable values and existing rest packs preserve ordinary template constraints and modes. Generic copy parameters may read-borrow or consume their private snapshot; concrete fresh owner arguments retain read/mutable/consume modes. Named and fresh receivers preserve their previous sequencing and NoConsume contracts. Symbolic stateful calls, resource type arguments, exclusive generic value references, partial field moves, saved owning methods and escaping lifetimes retain separate restrictions."

func cppGenericOwnerMethodsEvidence() []backendEvidence {
	return []backendEvidence{
		{"internal/cppfrontendtest/generic_owner_methods_00_preflight_test.go", "TestCPPFrontendGenericOwnerMethodsPreflight"},
		{"internal/cppfrontendtest/generic_owner_methods_00_preflight_test.go", "TestCPPFrontendGenericOwnerMethodsContracts"},
		{"internal/cppfrontendtest/generic_owner_methods_test.go", "TestCPPFrontendGenericOwnerMethods"},
		{"internal/cppfrontendtest/generic_owner_methods_allocations_test.go", "TestCPPFrontendGenericOwnerMethodsAllocations"},
		{"internal/cppfrontendtest/generic_owner_methods_validation_test.go", "TestCPPFrontendGenericOwnerMethodsShapes"},
		{"internal/cppfrontendtest/generic_owner_methods_validation_test.go", "TestCPPFrontendGenericOwnerMethodsRejections"},
		{"internal/cppfrontendtest/generic_owner_methods_validation_test.go", "TestCPPFrontendGenericOwnerMethodsResources"},
		{"internal/cppfrontendtest/generic_owner_methods_validation_test.go", "TestCPPFrontendGenericOwnerMethodsCompilerMemory"},
		{"internal/cppfrontendtest/generic_owner_methods_cli_test.go", "TestCPPFrontendGenericOwnerMethodsCLI"},
	}
}

func connectCPPSourceGenericOwnerMethods(rows []backendCapability) {
	for i := range rows {
		switch rows[i].ID {
		case "classes", "named-types", "aggregates", "automatic-ownership", "direct-functions", "methods", "portable-generics":
		default:
			continue
		}
		rows[i].Scope += cppGenericOwnerMethodsScope
		rows[i].Implementation = append(rows[i].Implementation, "frontend/cpp/owned_method_calls.cpp")
		rows[i].Evidence = append(rows[i].Evidence, cppGenericOwnerMethodsEvidence()...)
	}
}
