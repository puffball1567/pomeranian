package main

const cppNativeTypeModuleScope = " Source export type/import type clauses publish canonical native enum aliases and standalone CppObject owner aliases without runtime type objects or new allocations. Existing named, local, wildcard, diamond and type-namespace forwarding retain declaration origins and exact header/native-symbol/underlying identities. Enum array/record/callback aliases remain concrete values; native owner construction, inferred const/mutable borrowing, transfer and cleanup work through typed source wrappers. A nine-module graph with 33 public aliases compares 64×86 observations with handwritten Go, including eight enum value/callback widths and seven balanced native resource lifetimes per input. Source publication does not open native C/C++ public enum/owner ABI, resource-bearing callback/aggregate publication, arbitrary resource/reference/source-class aliases or generic aliases."

func cppNativeTypeModuleEvidence() []backendEvidence {
	return []backendEvidence{
		{"internal/cppfrontendtest/native_type_modules_test.go", "TestCPPFrontendNativeTypeModules"},
		{"internal/cppfrontendtest/native_type_modules_integration_test.go", "TestCPPFrontendNativeTypeModulesLibrary"},
		{"internal/cppfrontendtest/native_type_modules_integration_test.go", "TestCPPFrontendNativeTypeModulesCLI"},
		{"internal/cppfrontendtest/native_type_modules_integration_test.go", "TestCPPFrontendNativeTypeModulesTypeOnly"},
		{"internal/cppfrontendtest/native_type_modules_validation_test.go", "TestCPPFrontendNativeTypeModulesRejections"},
		{"internal/cppfrontendtest/native_type_modules_validation_test.go", "TestCPPFrontendNativeTypeModulesABIBoundaries"},
		{"internal/cppfrontendtest/native_type_modules_validation_test.go", "TestCPPFrontendNativeTypeModulesCompilerMemory"},
		{"internal/cppfrontendtest/enum_operations_example_test.go", "TestCPPFrontendEnumOperationsExample"},
	}
}

func connectCPPSourceNativeTypeModules(rows []backendCapability) {
	for i := range rows {
		if rows[i].ID != "named-types" && rows[i].ID != "source-module-imports" && rows[i].ID != "cpp-foreign-objects" && rows[i].ID != "closures-function-values" {
			continue
		}
		rows[i].Scope += cppNativeTypeModuleScope
		rows[i].Implementation = append(rows[i].Implementation, "frontend/cpp/source_type_exports.cpp", "frontend/cpp/source_modules.cpp", "frontend/cpp/type_aliases.cpp")
		if rows[i].ID == "closures-function-values" {
			rows[i].Implementation = append(rows[i].Implementation, "frontend/cpp/function_types.cpp")
		}
		rows[i].Evidence = append(rows[i].Evidence, cppNativeTypeModuleEvidence()...)
		if rows[i].ID == "named-types" {
			rows[i].Remaining = "Native public C++ nominal ABI identity, generic/local/recursive aliases, owning/reference aggregates and source-class alias publication contracts."
		}
	}
}
