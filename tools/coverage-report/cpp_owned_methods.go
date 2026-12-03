package main

const cppOwnedMethodScope = " Ordinary instance methods on owning classes retain their receiver through the KIR noConsume parameter contract. Read-only methods infer borrow; direct, helper-mediated and recursive mutation infer borrow-mut. Writable scalar/child fields, Box writes/replacement, owning-array methods and calls between setters and ordinary methods use existing checked storage. Receiver transfer/rebinding, mutation through const roots or getters, unstaged same-call owner alias conflicts and named-record partial moves reject. Independent owner results and whole-class transfers remain supported; copyable-class ordinary methods remain readonly value snapshots."

func cppOwnedMethodEvidence() []backendEvidence {
	return []backendEvidence{
		{"internal/cppfrontendtest/owned_method_00_preflight_test.go", "TestCPPFrontendOwnedMethodPreflight"},
		{"internal/cppfrontendtest/owned_method_00_preflight_test.go", "TestCPPFrontendOwnedMethodContracts"},
		{"internal/cppfrontendtest/owned_method_test.go", "TestCPPFrontendOwnedMethods"},
		{"internal/cppfrontendtest/owned_method_validation_test.go", "TestCPPFrontendOwnedMethodShapes"},
		{"internal/cppfrontendtest/owned_method_validation_test.go", "TestCPPFrontendOwnedMethodRejections"},
		{"internal/cppfrontendtest/owned_method_validation_test.go", "TestCPPFrontendOwnedMethodCompilerMemory"},
		{"internal/cppfrontendtest/owned_method_allocations_test.go", "TestCPPFrontendOwnedMethodAllocations"},
	}
}
func connectCPPSourceOwnedMethods(rows []backendCapability) {
	for i := range rows {
		switch rows[i].ID {
		case "classes", "named-types", "aggregates", "automatic-ownership":
		default:
			continue
		}
		rows[i].Scope += cppOwnedMethodScope
		rows[i].Implementation = append(rows[i].Implementation, "frontend/cpp/check.cpp", "frontend/cpp/lower.cpp")
		rows[i].Evidence = append(rows[i].Evidence, cppOwnedMethodEvidence()...)
	}
}
