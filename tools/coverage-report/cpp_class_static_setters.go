package main

const cppClassStaticSetterScope = " Static set properties accept one concrete nondefault/nonrest parameter and optional void annotation. Class/alias dot or literal-string writes lower to ordinary checked private void calls without static storage or an instance. Matched getter/setter types, arithmetic/string updates, numeric statement increments and lazy boolean/nullish updates preserve getter-before-RHS-before-setter ordering. Ordinary argument inference retains mutable Box borrows, owner consumption and automatic cleanup; source errors use the existing private-void/copied-scalar profile. Destructured record parameters, callbacks, imported helper modules and selected public scalar wrappers compose. Runtime qualifier shadowing, invalid accessor signatures, missing read/write accessors, dynamic keys and writes through getter-produced snapshots reject. Mutable backing static fields, generic/default/rest setters, expression-valued assignment, dependency class declarations and public native class/property ABI remain separate work."

func cppClassStaticSetterEvidence() []backendEvidence {
	return []backendEvidence{
		{"internal/cppfrontendtest/class_static_setters_test.go", "TestCPPFrontendClassStaticSetters"},
		{"internal/cppfrontendtest/class_static_setters_test.go", "TestCPPFrontendClassStaticSetterErrors"},
		{"internal/cppfrontendtest/class_static_setters_reference_test.go", "TestCPPFrontendClassStaticSetterReference"},
		{"internal/cppfrontendtest/class_static_setters_validation_test.go", "TestCPPFrontendClassStaticSetterShapes"},
		{"internal/cppfrontendtest/class_static_setters_validation_test.go", "TestCPPFrontendClassStaticSetterRejections"},
		{"internal/cppfrontendtest/class_static_setters_validation_test.go", "TestCPPFrontendClassStaticSetterCompilerMemory"},
		{"internal/cppfrontendtest/class_static_setters_integration_test.go", "TestCPPFrontendClassStaticSetterCLI"},
		{"internal/cppfrontendtest/class_static_setters_integration_test.go", "TestCPPFrontendClassStaticSetterLibrary"},
		{"internal/cppfrontendtest/class_static_setters_integration_test.go", "TestCPPFrontendClassStaticSetterOwnershipRejections"},
	}
}
func connectCPPSourceClassStaticSetters(rows []backendCapability) {
	for i := range rows {
		switch rows[i].ID {
		case "classes", "direct-functions", "automatic-ownership":
		default:
			continue
		}
		rows[i].Scope += cppClassStaticSetterScope
		rows[i].Implementation = append(rows[i].Implementation, "frontend/cpp/class_static_setters.cpp", "frontend/cpp/class_static_setters.hpp", "frontend/cpp/class_static_getters.cpp", "frontend/cpp/classes.cpp", "frontend/cpp/parser.cpp", "frontend/cpp/check.cpp")
		rows[i].Evidence = append(rows[i].Evidence, cppClassStaticSetterEvidence()...)
	}
}
