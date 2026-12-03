package main

const cppOwnerDefaultsScope = " Owning instance methods inherit nonconsuming receiver contracts into compiler-generated default adapters by checked target identity and erased receiver type. Omitted/defaulted trailing arguments support receiver reads, default dependencies, nested mutating methods and fresh Box construction/replacement with automatic cleanup. Explicit concrete copy-value operands snapshot before default evaluation; defaults run in declaration order before the body, and supplied arguments suppress their defaults. Readonly adapters remain readable on const roots; mutable adapters, getter-to-mutator calls, receiver consumption, live references and use after moves retain ordinary KIR rejection. Free/static default functions retain their inferred consume modes; generic/rest/indirect call profiles remain separately bounded."

func cppOwnerDefaultsEvidence() []backendEvidence {
	return []backendEvidence{
		{"internal/cppfrontendtest/owner_defaults_00_preflight_test.go", "TestCPPFrontendOwnerDefaultsPreflight"},
		{"internal/cppfrontendtest/owner_defaults_00_preflight_test.go", "TestCPPFrontendOwnerDefaultsContracts"},
		{"internal/cppfrontendtest/owner_defaults_test.go", "TestCPPFrontendOwnerDefaults"},
		{"internal/cppfrontendtest/owner_defaults_allocations_test.go", "TestCPPFrontendOwnerDefaultsAllocations"},
		{"internal/cppfrontendtest/owner_defaults_validation_test.go", "TestCPPFrontendOwnerDefaultsShapes"},
		{"internal/cppfrontendtest/owner_defaults_validation_test.go", "TestCPPFrontendOwnerDefaultsRejections"},
		{"internal/cppfrontendtest/owner_defaults_validation_test.go", "TestCPPFrontendOwnerDefaultsCompilerMemory"},
	}
}
func connectCPPSourceOwnerDefaults(rows []backendCapability) {
	for i := range rows {
		switch rows[i].ID {
		case "classes", "named-types", "aggregates", "automatic-ownership", "direct-functions", "methods":
		default:
			continue
		}
		rows[i].Scope += cppOwnerDefaultsScope
		rows[i].Implementation = append(rows[i].Implementation, "frontend/cpp/owned_method_calls.cpp", "frontend/cpp/owned_method_calls.hpp", "frontend/cpp/default_parameters.cpp", "frontend/cpp/lower.cpp")
		rows[i].Evidence = append(rows[i].Evidence, cppOwnerDefaultsEvidence()...)
	}
}
