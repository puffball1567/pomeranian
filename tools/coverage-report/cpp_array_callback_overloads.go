package main

func connectCPPSourceArrayCallbackOverloads(rows []backendCapability) {
	for i := range rows {
		switch rows[i].ID {
		case "direct-functions", "portable-generics", "arrays", "slices", "methods", "closures-function-values", "source-module-imports":
		default:
			continue
		}
		rows[i].Scope += " Array algorithms select ordinary non-generic callback overloads by exact element/comparator/index types and checked reduction seeds. Shared seed types provide literal context; competing accumulator types require independent seed evidence. Multiple accepted arities remain ambiguous and callback results do not choose the target. Static references retain class-qualifier shadow checks, and named static generics use the established deduction/default policy. Source-star diamonds, owning payloads, nullable getter fallbacks, default-bearing callbacks and concrete scalar clients retain ordinary checks. A 1,024-input twelve-family Go comparison covers complete fixed/owning arrays and results; static/overload target selection introduces no runtime dispatcher or new KIR operation."
		rows[i].Implementation = append(rows[i].Implementation, "frontend/cpp/array_callback_overloads.cpp", "frontend/cpp/array_callback_overloads.hpp", "frontend/cpp/array_callback_inference.cpp", "frontend/cpp/class_static_getters.cpp", "frontend/cpp/function_overloads.cpp")
		rows[i].Evidence = append(rows[i].Evidence,
			backendEvidence{"internal/cppfrontendtest/array_callback_overloads_test.go", "TestCPPFrontendArrayCallbackOverloadsTransport"},
			backendEvidence{"internal/cppfrontendtest/array_callback_overloads_test.go", "TestCPPFrontendArrayCallbackOverloads"},
			backendEvidence{"internal/cppfrontendtest/array_callback_overloads_integration_test.go", "TestCPPFrontendArrayCallbackOverloadsShapes"},
			backendEvidence{"internal/cppfrontendtest/array_callback_overloads_integration_test.go", "TestCPPFrontendArrayCallbackOverloadsEffects"},
			backendEvidence{"internal/cppfrontendtest/array_callback_overloads_integration_test.go", "TestCPPFrontendArrayCallbackOverloadsCLI"},
			backendEvidence{"internal/cppfrontendtest/array_callback_overloads_library_test.go", "TestCPPFrontendArrayCallbackOverloadsLibrary"},
			backendEvidence{"internal/cppfrontendtest/array_callback_overloads_validation_test.go", "TestCPPFrontendArrayCallbackOverloadsRejections"},
			backendEvidence{"internal/cppfrontendtest/array_callback_overloads_validation_test.go", "TestCPPFrontendArrayCallbackOverloadsLegacy"},
			backendEvidence{"internal/cppfrontendtest/array_callback_overloads_validation_test.go", "TestCPPFrontendArrayCallbackOverloadsCompilerMemory"})
	}
}
