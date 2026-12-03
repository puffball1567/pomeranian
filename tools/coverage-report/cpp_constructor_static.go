package main

const cppConstructorStaticScope = " Constructor first-initialization leaf groups accept static property writes as ordinary call effects. Conditional/nested/switch field initialization, loop break/continue, incoming-field updates and completing returns retain existing definite-initialization rules. Alias/quoted writes, ordered compound/logical updates, fresh local Box borrowing/consumption, owning string snapshots, bound methods and imported helper/public scalar wrappers compose without a new KIR node or runtime. Partial-object reads/escapes, mismatched branch field sets, loop-first initialization, qualifier shadowing, readonly writes and owner reuse remain rejected; captured owner and constructor/error profile limits are unchanged."

func cppConstructorStaticEvidence() []backendEvidence {
	return []backendEvidence{
		{"internal/cppfrontendtest/constructor_static_test.go", "TestCPPFrontendConstructorStaticWrites"},
		{"internal/cppfrontendtest/constructor_static_test.go", "TestCPPFrontendConstructorStaticStandalone"},
		{"internal/cppfrontendtest/constructor_static_reference_test.go", "TestCPPFrontendConstructorStaticReference"},
		{"internal/cppfrontendtest/constructor_static_validation_test.go", "TestCPPFrontendConstructorStaticShapes"},
		{"internal/cppfrontendtest/constructor_static_validation_test.go", "TestCPPFrontendConstructorStaticRejections"},
		{"internal/cppfrontendtest/constructor_static_validation_test.go", "TestCPPFrontendConstructorStaticCompilerMemory"},
		{"internal/cppfrontendtest/constructor_static_validation_test.go", "TestCPPFrontendConstructorStaticOwnershipRejection"},
		{"internal/cppfrontendtest/constructor_static_integration_test.go", "TestCPPFrontendConstructorStaticCLI"},
		{"internal/cppfrontendtest/constructor_static_integration_test.go", "TestCPPFrontendConstructorStaticLibrary"},
	}
}
func connectCPPSourceConstructorStatic(rows []backendCapability) {
	for i := range rows {
		switch rows[i].ID {
		case "classes", "direct-functions", "automatic-ownership":
		default:
			continue
		}
		rows[i].Scope += cppConstructorStaticScope
		rows[i].Implementation = append(rows[i].Implementation, "frontend/cpp/class_initialization_leaves.cpp", "frontend/cpp/class_constructors.cpp", "frontend/cpp/class_static_setters.cpp")
		rows[i].Evidence = append(rows[i].Evidence, cppConstructorStaticEvidence()...)
	}
}
