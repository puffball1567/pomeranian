package main

const cppConstructorCatchScope = " Constructor initialization leaves retain internally handled source try/catch effects. Protected bodies and handlers may update local values and already initialized fields, including through nested switches/loops; lexically enclosed rethrows, mutable catch bindings, loop jumps, deferred cleanup and fresh local owner lifetimes compose. Catch bindings shadow outer values only inside their handlers, including outer Ref/TDZ names; protected-body dependencies remain visible. Unmatched exceptional field initialization outside the separately checked complete-arm join profile, escaping constructor errors, partial-object reads and exceptional joins that consume/rebind outer owners remain rejected. Existing KIR/error/ownership/runtime profiles are unchanged."

func cppConstructorCatchEvidence() []backendEvidence {
	return []backendEvidence{
		{"internal/cppfrontendtest/constructor_catch_test.go", "TestCPPFrontendConstructorCatch"},
		{"internal/cppfrontendtest/constructor_catch_test.go", "TestCPPFrontendConstructorCatchStandalone"},
		{"internal/cppfrontendtest/constructor_catch_reference_test.go", "TestCPPFrontendConstructorCatchReference"},
		{"internal/cppfrontendtest/constructor_catch_validation_test.go", "TestCPPFrontendConstructorCatchShapes"},
		{"internal/cppfrontendtest/constructor_catch_validation_test.go", "TestCPPFrontendConstructorCatchRejections"},
		{"internal/cppfrontendtest/constructor_catch_validation_test.go", "TestCPPFrontendConstructorCatchCompilerMemory"},
		{"internal/cppfrontendtest/constructor_catch_validation_test.go", "TestCPPFrontendConstructorCatchOwnershipRejections"},
		{"internal/cppfrontendtest/constructor_catch_integration_test.go", "TestCPPFrontendConstructorCatchCLI"},
		{"internal/cppfrontendtest/constructor_catch_integration_test.go", "TestCPPFrontendConstructorCatchLibrary"},
	}
}
func connectCPPSourceConstructorCatch(rows []backendCapability) {
	for i := range rows {
		switch rows[i].ID {
		case "classes", "direct-functions", "automatic-ownership", "exceptions-panic", "switches", "while-loops", "for-loops", "loop-jumps", "deferred-cleanup", "closures-function-values":
		default:
			continue
		}
		rows[i].Scope += cppConstructorCatchScope
		rows[i].Implementation = append(rows[i].Implementation, "frontend/cpp/class_initialization_effects.cpp", "frontend/cpp/class_constructors.cpp", "frontend/cpp/local_arrows.cpp")
		rows[i].Evidence = append(rows[i].Evidence, cppConstructorCatchEvidence()...)
	}
}
