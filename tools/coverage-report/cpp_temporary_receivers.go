package main

const cppTemporaryReceiversScope = " Fresh owning instance receivers are materialized once before explicit arguments and retained through nonconsuming read/mutable calls, including no-argument methods and default adapters. Construction, factories, forwarded ownership and lazy owner selection retain normal source transfers; later argument reads of a consumed source reject. Fresh argument modes, returned independent owners and automatic destruction remain checked. Named receiver late-borrow behavior is unchanged; projected receivers, escaping references, generic/indirect methods and named-owner argument materialization retain separate limits."

func cppTemporaryReceiversEvidence() []backendEvidence {
	return []backendEvidence{
		{"internal/cppfrontendtest/temporary_receivers_00_preflight_test.go", "TestCPPFrontendTemporaryReceiversPreflight"},
		{"internal/cppfrontendtest/temporary_receivers_00_preflight_test.go", "TestCPPFrontendTemporaryReceiversContracts"},
		{"internal/cppfrontendtest/temporary_receivers_test.go", "TestCPPFrontendTemporaryReceivers"},
		{"internal/cppfrontendtest/temporary_receivers_allocations_test.go", "TestCPPFrontendTemporaryReceiversAllocations"},
		{"internal/cppfrontendtest/temporary_receivers_validation_test.go", "TestCPPFrontendTemporaryReceiversShapes"},
		{"internal/cppfrontendtest/temporary_receivers_validation_test.go", "TestCPPFrontendTemporaryReceiversRejections"},
		{"internal/cppfrontendtest/temporary_receivers_validation_test.go", "TestCPPFrontendTemporaryReceiversResources"},
		{"internal/cppfrontendtest/temporary_receivers_validation_test.go", "TestCPPFrontendTemporaryReceiversCompilerMemory"},
		{"internal/cppfrontendtest/temporary_receivers_cli_test.go", "TestCPPFrontendTemporaryReceiversCLI"},
	}
}

func connectCPPSourceTemporaryReceivers(rows []backendCapability) {
	for i := range rows {
		switch rows[i].ID {
		case "classes", "named-types", "aggregates", "automatic-ownership", "direct-functions", "methods":
		default:
			continue
		}
		rows[i].Scope += cppTemporaryReceiversScope
		rows[i].Implementation = append(rows[i].Implementation, "frontend/cpp/owned_method_calls.cpp")
		rows[i].Evidence = append(rows[i].Evidence, cppTemporaryReceiversEvidence()...)
	}
}
