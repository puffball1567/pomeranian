package main

const cppNamedOwnerMethodsScope = " Owning instance snapshots retain whole named owner arguments by reference through the final invocation, without copying or early movement. Independent values and fresh owners finish first; final readonly/mutable/consume modes share one alias check and every retained name is rechecked for intervening transfers. Readonly duplicates are permitted, conflicting receiver/argument roots reject, and named consumes update caller moved state only at the call. Concrete Box/owning-array/record/bounded/native slots, existing defaults and closed generic values use the same checks; returned owners remain live. Projected fields, reference/shared/task/channel arguments, symbolic generic lifetimes and enclosing unstaged conflicts retain separate restrictions."

func cppNamedOwnerMethodsEvidence() []backendEvidence {
	return []backendEvidence{
		{"internal/cppfrontendtest/named_owner_methods_00_preflight_test.go", "TestCPPFrontendNamedOwnerMethodsPreflight"},
		{"internal/cppfrontendtest/named_owner_methods_00_preflight_test.go", "TestCPPFrontendNamedOwnerMethodsContracts"},
		{"internal/cppfrontendtest/named_owner_methods_test.go", "TestCPPFrontendNamedOwnerMethods"},
		{"internal/cppfrontendtest/named_owner_methods_allocations_test.go", "TestCPPFrontendNamedOwnerMethodsAllocations"},
		{"internal/cppfrontendtest/named_owner_methods_validation_test.go", "TestCPPFrontendNamedOwnerMethodsShapes"},
		{"internal/cppfrontendtest/named_owner_methods_validation_test.go", "TestCPPFrontendNamedOwnerMethodsRejections"},
		{"internal/cppfrontendtest/named_owner_methods_validation_test.go", "TestCPPFrontendNamedOwnerMethodsResources"},
		{"internal/cppfrontendtest/named_owner_methods_validation_test.go", "TestCPPFrontendNamedOwnerMethodsCompilerMemory"},
		{"internal/cppfrontendtest/named_owner_methods_cli_test.go", "TestCPPFrontendNamedOwnerMethodsCLI"},
	}
}

func connectCPPSourceNamedOwnerMethods(rows []backendCapability) {
	for i := range rows {
		switch rows[i].ID {
		case "classes", "named-types", "aggregates", "automatic-ownership", "direct-functions", "methods", "portable-generics":
		default:
			continue
		}
		rows[i].Scope += cppNamedOwnerMethodsScope
		rows[i].Implementation = append(rows[i].Implementation, "frontend/cpp/owned_method_calls.cpp")
		rows[i].Evidence = append(rows[i].Evidence, cppNamedOwnerMethodsEvidence()...)
	}
}
