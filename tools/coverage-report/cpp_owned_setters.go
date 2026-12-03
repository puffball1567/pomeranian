package main

const cppOwnedSetterScope = " Classes with direct Box or owning-array fields support nonconsuming setter receivers through an explicit KIR borrow-mut contract; getters retain explicit read-only borrows. Computed copyable RHS values and fresh owner construction finish before the exclusive setter call. Stable owner arguments keep inferred borrow/consume modes. Whole-class moves remain tracked; consuming the receiver, mutating it from a getter, readonly mutation through helpers and named-record partial moves reject. Existing owner-field replacement releases the former owner automatically. No user memory-management syntax or ownership-check exemption is added."

func cppOwnedSetterEvidence() []backendEvidence {
	return []backendEvidence{
		{"internal/cppfrontendtest/owned_setter_00_preflight_test.go", "TestCPPFrontendOwnedSetterPreflight"},
		{"internal/cppfrontendtest/owned_setter_00_preflight_test.go", "TestCPPFrontendOwnedSetterContracts"},
		{"internal/cppfrontendtest/owned_setter_test.go", "TestCPPFrontendOwnedSetters"},
		{"internal/cppfrontendtest/owned_setter_validation_test.go", "TestCPPFrontendOwnedSetterShapes"},
		{"internal/cppfrontendtest/owned_setter_validation_test.go", "TestCPPFrontendOwnedSetterRejections"},
		{"internal/cppfrontendtest/owned_setter_validation_test.go", "TestCPPFrontendOwnedSetterCompilerMemory"},
		{"internal/cppfrontendtest/owned_setter_allocations_test.go", "TestCPPFrontendOwnedSetterAllocations"},
	}
}

func connectCPPSourceOwnedSetters(rows []backendCapability) {
	for i := range rows {
		switch rows[i].ID {
		case "classes", "named-types", "aggregates", "automatic-ownership":
		default:
			continue
		}
		rows[i].Scope += cppOwnedSetterScope
		rows[i].Implementation = append(rows[i].Implementation, "frontend/cpp/owned_class_setters.cpp", "frontend/cpp/owned_class_setters.hpp", "frontend/cpp/class_setters.cpp", "frontend/cpp/lower.cpp", "frontend/cpp/check.cpp")
		rows[i].Evidence = append(rows[i].Evidence, cppOwnedSetterEvidence()...)
	}
}
