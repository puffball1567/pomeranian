package main

const cppConstructorAbandonedScope = " Handled error-only constructor guards may initialize and update scoped fresh fields before throwing. The shared control-flow exit set must contain only source throws, excluding completion and escaping loop/switch transfers. Abandoned fresh field facts do not reach the successful path or handler; writes to already initialized field parameters survive recovery. Whole-object reads still require complete initialization, all discarded code is type/scope checked, and automatic string/Box cleanup, local loops/switches, nested rethrows and scoped deferred work compose. No throwing value-helper ABI, new KIR operation or manual memory requirement is introduced."

func cppConstructorAbandonedEvidence() []backendEvidence {
	return []backendEvidence{
		{"internal/cppfrontendtest/constructor_abandoned_test.go", "TestCPPFrontendConstructorAbandonedDifferential"},
		{"internal/cppfrontendtest/constructor_abandoned_shapes_test.go", "TestCPPFrontendConstructorAbandonedShapes"},
		{"internal/cppfrontendtest/constructor_abandoned_validation_test.go", "TestCPPFrontendConstructorAbandonedRejections"},
		{"internal/cppfrontendtest/constructor_abandoned_validation_test.go", "TestCPPFrontendConstructorAbandonedCompilerMemory"},
		{"internal/cppfrontendtest/constructor_abandoned_integration_test.go", "TestCPPFrontendConstructorAbandonedCLI"},
		{"internal/cppfrontendtest/constructor_abandoned_integration_test.go", "TestCPPFrontendConstructorAbandonedLibrary"},
	}
}
