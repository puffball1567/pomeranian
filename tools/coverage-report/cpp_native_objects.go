package main

func cppNativeObjectsCapability() backendCapability {
	row := implementedBackend("cpp-foreign-objects", "C++ constructors, methods, foreign owners/borrows, deleters and automatic lifetime integration.", syntaxPartial,
		"Catalog-described move-only native classes are held inline with automatic C++ destruction. Nonthrowing scalar constructors and exact const/mutable method signatures lower to native C++ construction and pointer-to-member calls. Owner transfer, replacement, read-only/mutable borrowing and helper inference use checked KIR ownership; bindings require explicit trusted nonescape contracts.",
		"Nonmovable/throwing classes, reference-valued method results, aggregate storage, inheritance/upcasts, custom external deleters, general template classes and verified native contracts. Initial source calls use named constructor/method bindings rather than new/member syntax; native owners remain private and hosted.", syntaxUnsupported,
		backendEvidence{"kir/native_objects_test.go", "TestNativeObjectOwnership"},
		backendEvidence{"kir/native_objects_test.go", "TestNativeObjectRejections"},
		backendEvidence{"internal/cppbindings/native_objects_test.go", "TestNativeObjectCatalog"},
		backendEvidence{"internal/cppfrontendtest/native_objects_test.go", "TestCPPFrontendNativeObjectsDifferential"},
		backendEvidence{"internal/cppfrontendtest/native_objects_test.go", "TestCPPFrontendNativeObjectsRejections"},
		backendEvidence{"internal/cppfrontendtest/native_objects_test.go", "TestCPPFrontendNativeObjectsCompilerMemory"},
		backendEvidence{"internal/cppfrontendtest/native_objects_signature_test.go", "TestCPPFrontendNativeObjectsSignatures"},
		backendEvidence{"internal/cppfrontendtest/native_objects_integration_test.go", "TestCPPFrontendNativeObjectsModules"},
		backendEvidence{"internal/cppfrontendtest/native_objects_integration_test.go", "TestCPPFrontendNativeObjectsLibrary"})
	row.Implementation = []string{"kir/native_objects.go", "kir/native_object_contracts.go", "kir/native_member_templates.go", "kir/native_object_emit.go", "kir/native_owner_runtime.go", "kir/native_object_arguments.go", "kir/native_argument_emit.go", "kir/native_consuming_arguments.go", "kir/native_owner_results.go", "kir/foreign_cpp.go", "kir/ownership.go", "kir/validate.go", "kir/emit_cpp.go", "kir/foreign_effects.go", "internal/cppbindings/prelude.go"}
	row.Implementation = append(row.Implementation, "kir/native_reference_results.go", "kir/native_value_arrays.go", "kir/native_strings.go", "kir/native_string_view_results.go", "kir/native_snapshot_arguments.go", "kir/native_scalar_conversions.go", "kir/native_operator_names.go", "internal/cppbindings/discovery_scalar_conversions.go")
	return row
}

func connectCPPSourceNativeObjects(rows []backendCapability) {
	for i := range rows {
		if rows[i].ID != "cpp-foreign-objects" {
			continue
		}
		row := cppNativeObjectsCapability()
		row.SourceStatus = syntaxPartial
		row.Implementation = []string{"frontend/cpp/native_objects.cpp", "frontend/cpp/native_objects.hpp", "frontend/cpp/parser.cpp", "frontend/cpp/type_aliases.cpp", "frontend/cpp/owned_values.cpp", "frontend/cpp/lower.cpp", "frontend/cpp/function_types.cpp", "frontend/cpp/capture_environments.cpp", "frontend/cpp/records.cpp"}
		// Source evidence must exercise the checked driver, not constructed KIR.
		row.Evidence = row.Evidence[3:]
		rows[i] = row
	}
}
