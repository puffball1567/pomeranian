package main

const cppTemporaryFieldMethodsScope = " Owning instance snapshots retain independent whole-record temporaries through invocation and borrow, mutate or consume their direct Box/owning-array fields only at the final call. Factory/constructor/selection/spread roots finish once before later values, remaining fields clean up automatically and transferred results survive root destruction. Root construction transfers precede later reads and remain visible to enclosing aliases; named-record partial moves remain rejected. Named/fresh receivers, closed generic/default adapters and mixed native/bounded owners compose with this profile. Nested projected roots, reference results and symbolic ownership remain separate."

func cppTemporaryFieldMethodsEvidence() []backendEvidence {
	return []backendEvidence{
		{"internal/cppfrontendtest/temporary_field_methods_00_preflight_test.go", "TestCPPFrontendTemporaryFieldMethodsPreflight"},
		{"internal/cppfrontendtest/temporary_field_methods_00_preflight_test.go", "TestCPPFrontendTemporaryFieldMethodsContracts"},
		{"internal/cppfrontendtest/temporary_field_methods_test.go", "TestCPPFrontendTemporaryFieldMethods"},
		{"internal/cppfrontendtest/temporary_field_methods_allocations_test.go", "TestCPPFrontendTemporaryFieldMethodsAllocations"},
		{"internal/cppfrontendtest/temporary_field_methods_validation_test.go", "TestCPPFrontendTemporaryFieldMethodsShapes"},
		{"internal/cppfrontendtest/temporary_field_methods_validation_test.go", "TestCPPFrontendTemporaryFieldMethodsRejections"},
		{"internal/cppfrontendtest/temporary_field_methods_validation_test.go", "TestCPPFrontendTemporaryFieldMethodsResources"},
		{"internal/cppfrontendtest/temporary_field_methods_validation_test.go", "TestCPPFrontendTemporaryFieldMethodsCompilerMemory"},
		{"internal/cppfrontendtest/temporary_field_methods_cli_test.go", "TestCPPFrontendTemporaryFieldMethodsCLI"},
	}
}

func connectCPPSourceTemporaryFieldMethods(rows []backendCapability) {
	for i := range rows {
		switch rows[i].ID {
		case "classes", "named-types", "aggregates", "automatic-ownership", "direct-functions", "methods", "portable-generics":
		default:
			continue
		}
		rows[i].Scope += cppTemporaryFieldMethodsScope
		rows[i].Implementation = append(rows[i].Implementation, "frontend/cpp/owned_method_calls.cpp")
		rows[i].Evidence = append(rows[i].Evidence, cppTemporaryFieldMethodsEvidence()...)
	}
}
