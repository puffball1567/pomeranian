package main

const cppConstructorTryFieldsScope = " Constructor try/catch decisions join complete fresh field sets on normal and recovered paths. A protected arm that only throws contributes no successful field values; initialized incoming fields preserve writes performed before recovery. Private arm returns keep fresh declarations scoped and reject handler reads of protected-only values. Successful if/else arms opposite an error-only arm may first-initialize fields before subsequent protected work, with either guard polarity, branch-local owners/captures and scoped cleanup. Conditional throws, scalar/aggregate/string fields, whole-object snapshots after completion, owning local unwinding, deferred arguments, catch shadowing and concrete source/native scalar wrappers compose. Helpers reject constructor completion/escaping jumps, unmatched field sets, loops that first-initialize fields and exceptional outer-owner joins. Each initialization try is limited to 4096 retained statements; error/runtime/KIR semantics remain unchanged." + cppConstructorAbandonedScope

func cppConstructorTryFieldsEvidence() []backendEvidence {
	return append([]backendEvidence{
		{"internal/cppfrontendtest/constructor_try_fields_test.go", "TestCPPFrontendConstructorTryFields"},
		{"internal/cppfrontendtest/constructor_try_fields_test.go", "TestCPPFrontendConstructorTryFieldsStandalone"},
		{"internal/cppfrontendtest/constructor_try_fields_reference_test.go", "TestCPPFrontendConstructorTryFieldsReference"},
		{"internal/cppfrontendtest/constructor_try_fields_validation_test.go", "TestCPPFrontendConstructorTryFieldsShapes"},
		{"internal/cppfrontendtest/constructor_try_fields_validation_test.go", "TestCPPFrontendConstructorTryFieldsRejections"},
		{"internal/cppfrontendtest/constructor_try_fields_validation_test.go", "TestCPPFrontendConstructorTryFieldsCompilerMemory"},
		{"internal/cppfrontendtest/constructor_try_fields_validation_test.go", "TestCPPFrontendConstructorTryFieldsOwnershipRejections"},
		{"internal/cppfrontendtest/constructor_try_fields_integration_test.go", "TestCPPFrontendConstructorTryFieldsCLI"},
		{"internal/cppfrontendtest/constructor_try_fields_integration_test.go", "TestCPPFrontendConstructorTryFieldsLibrary"},
		{"internal/cppfrontendtest/constructor_try_guards_test.go", "TestCPPFrontendConstructorTryGuardsDifferential"},
		{"internal/cppfrontendtest/constructor_try_guards_test.go", "TestCPPFrontendConstructorTryGuardsReference"},
		{"internal/cppfrontendtest/constructor_try_guards_validation_test.go", "TestCPPFrontendConstructorTryGuardsShapes"},
		{"internal/cppfrontendtest/constructor_try_guards_validation_test.go", "TestCPPFrontendConstructorTryGuardsRejections"},
		{"internal/cppfrontendtest/constructor_try_guards_validation_test.go", "TestCPPFrontendConstructorTryGuardsCompilerMemory"},
		{"internal/cppfrontendtest/constructor_try_guards_integration_test.go", "TestCPPFrontendConstructorTryGuardsCLI"},
		{"internal/cppfrontendtest/constructor_try_guards_integration_test.go", "TestCPPFrontendConstructorTryGuardsLibrary"},
		{"internal/cppfrontendtest/constructor_try_guards_strings_test.go", "TestCPPFrontendConstructorTryGuardsStrings"},
		{"internal/cppfrontendtest/constructor_try_guards_order_test.go", "TestCPPFrontendConstructorTryGuardsOrder"},
	}, cppConstructorAbandonedEvidence()...)
}
func connectCPPSourceConstructorTryFields(rows []backendCapability) {
	for i := range rows {
		switch rows[i].ID {
		case "classes", "direct-functions", "automatic-ownership", "exceptions-panic", "blocks-conditionals", "deferred-cleanup":
		default:
			continue
		}
		rows[i].Scope += cppConstructorTryFieldsScope
		rows[i].Implementation = append(rows[i].Implementation, "frontend/cpp/class_try_initialization.cpp", "frontend/cpp/class_initialization_leaves.cpp", "frontend/cpp/class_constructors.cpp", "frontend/cpp/class_initialization_exits.cpp", "frontend/cpp/class_initialization_exits.hpp", "frontend/cpp/control_flow.cpp")
		rows[i].Evidence = append(rows[i].Evidence, cppConstructorTryFieldsEvidence()...)
	}
}
