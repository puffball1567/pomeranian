package main

const cppFieldOwnerMethodsScope = " Owning instance snapshots borrow direct Box/owning-array fields of stable named owning records without copying or extracting them. Independent value/fresh arguments finish before member binding, so completed field replacement is observed. The whole record root is rechecked for liveness, mutable capability and final aliases; readonly duplicates are allowed, exclusive aliases reject even across different fields. Named/fresh receivers and existing defaults/closed generic values compose with these checks. Named-record partial field consumption, nested projected roots and symbolic lifetimes remain restricted; independent temporary fields use their separate retained-root profile."

func cppFieldOwnerMethodsEvidence() []backendEvidence {
	return []backendEvidence{
		{"internal/cppfrontendtest/field_owner_methods_00_preflight_test.go", "TestCPPFrontendFieldOwnerMethodsPreflight"},
		{"internal/cppfrontendtest/field_owner_methods_00_preflight_test.go", "TestCPPFrontendFieldOwnerMethodsContracts"},
		{"internal/cppfrontendtest/field_owner_methods_test.go", "TestCPPFrontendFieldOwnerMethods"},
		{"internal/cppfrontendtest/field_owner_methods_allocations_test.go", "TestCPPFrontendFieldOwnerMethodsAllocations"},
		{"internal/cppfrontendtest/field_owner_methods_validation_test.go", "TestCPPFrontendFieldOwnerMethodsShapes"},
		{"internal/cppfrontendtest/field_owner_methods_validation_test.go", "TestCPPFrontendFieldOwnerMethodsRejections"},
		{"internal/cppfrontendtest/field_owner_methods_validation_test.go", "TestCPPFrontendFieldOwnerMethodsResources"},
		{"internal/cppfrontendtest/field_owner_methods_validation_test.go", "TestCPPFrontendFieldOwnerMethodsCompilerMemory"},
		{"internal/cppfrontendtest/field_owner_methods_cli_test.go", "TestCPPFrontendFieldOwnerMethodsCLI"},
	}
}

func connectCPPSourceFieldOwnerMethods(rows []backendCapability) {
	for i := range rows {
		switch rows[i].ID {
		case "classes", "named-types", "aggregates", "automatic-ownership", "direct-functions", "methods", "portable-generics":
		default:
			continue
		}
		rows[i].Scope += cppFieldOwnerMethodsScope
		rows[i].Implementation = append(rows[i].Implementation, "frontend/cpp/owned_method_calls.cpp")
		rows[i].Evidence = append(rows[i].Evidence, cppFieldOwnerMethodsEvidence()...)
	}
}
