package main

const cppNamespaceDataScope = " Namespace blocks declare transparent type aliases and explicitly typed compile-time constants alongside functions. Nearest namespace/ancestor lookup, qualified access, root namespace aliases, same-module reopening and dependency-ordered forward references compose. Array extents retain declaration context; type/value dependency cycles and member-kind collisions reject. Fixed arrays, records, callbacks, generic specialization, lexical local/capture shadowing and automatic owning-record borrows/replacement retain existing contracts. Source-module root type/function wrappers and scalar C++/C ABI library boundaries compose. Constants reuse existing compile-time value rules without runtime global storage or initialization."

func cppNamespaceDataEvidence() []backendEvidence {
	return []backendEvidence{
		{"internal/cppfrontendtest/namespace_data_test.go", "TestCPPFrontendNamespaceData"},
		{"internal/cppfrontendtest/namespace_data_test.go", "TestCPPFrontendNamespaceDataCompositions"},
		{"internal/cppfrontendtest/namespace_data_reference_test.go", "TestCPPFrontendNamespaceDataReference"},
		{"internal/cppfrontendtest/namespace_data_cli_test.go", "TestCPPFrontendNamespaceDataCLI"},
		{"internal/cppfrontendtest/namespace_data_cli_test.go", "TestCPPFrontendNamespaceDataFreestanding"},
		{"internal/cppfrontendtest/namespace_data_library_test.go", "TestCPPFrontendNamespaceDataLibrary"},
		{"internal/cppfrontendtest/namespace_data_validation_test.go", "TestCPPFrontendNamespaceDataRejections"},
		{"internal/cppfrontendtest/namespace_data_validation_test.go", "TestCPPFrontendNamespaceDataCompilerMemory"},
	}
}

func connectCPPSourceNamespaceData(rows []backendCapability) {
	for i := range rows {
		switch rows[i].ID {
		case "named-types", "constants", "global-initialization", "aggregates":
		default:
			continue
		}
		rows[i].Scope += cppNamespaceDataScope + cppScopedNamespaceAliasesScope
		rows[i].Implementation = append(rows[i].Implementation, "frontend/cpp/namespace_data_tokens.cpp", "frontend/cpp/namespace_declarations.cpp", "frontend/cpp/namespace_lookup.cpp", "frontend/cpp/type_aliases.cpp", "frontend/cpp/module_resolution.cpp", "frontend/cpp/namespace_alias_binding.cpp")
		rows[i].Evidence = append(rows[i].Evidence, cppNamespaceDataEvidence()...)
		rows[i].Evidence = append(rows[i].Evidence, cppScopedNamespaceAliasesEvidence()...)
	}
}
