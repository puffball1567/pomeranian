package main

const cppNamespaceDeclarationsScope = " Top-level namespace blocks group ordinary named functions under checked qualified lookup. Namespace reopening retains one overload family per member; same-named members in different scopes/modules remain distinct. Unqualified internal calls/references prefer the containing scope while lexical parameters, locals and captured arrows retain shadowing. Root type aliases, generics, defaults, callbacks, bounded recursion and automatic owner replacement compose. Functions lower to existing typed KIR calls without a runtime namespace object. Separate module imports and private namespaces behind public scalar C++/C ABI wrappers compose; scalar-only namespaces retain the existing freestanding profile. Namespace-local classes/imports, using declarations, namespace exports/objects, extension methods and direct public native namespace ABI remain separate work." + cppNestedNamespacesScope + cppNamespaceAliasesScope + cppNamespaceDataScope

func cppNamespaceDeclarationsEvidence() []backendEvidence {
	evidence := []backendEvidence{
		{"internal/cppfrontendtest/namespace_declarations_test.go", "TestCPPFrontendNamespaceDeclarations"},
		{"internal/cppfrontendtest/namespace_declarations_test.go", "TestCPPFrontendNamespaceCompositions"},
		{"internal/cppfrontendtest/namespace_declarations_reference_test.go", "TestCPPFrontendNamespaceReference"},
		{"internal/cppfrontendtest/namespace_declarations_cli_test.go", "TestCPPFrontendNamespaceCLI"},
		{"internal/cppfrontendtest/namespace_declarations_cli_test.go", "TestCPPFrontendNamespaceFreestanding"},
		{"internal/cppfrontendtest/namespace_declarations_library_test.go", "TestCPPFrontendNamespaceLibrary"},
		{"internal/cppfrontendtest/namespace_declarations_validation_test.go", "TestCPPFrontendNamespaceRejections"},
		{"internal/cppfrontendtest/namespace_declarations_validation_test.go", "TestCPPFrontendNamespaceCompilerMemory"},
	}
	evidence = append(evidence, cppNestedNamespacesEvidence()...)
	evidence = append(evidence, cppNamespaceAliasesEvidence()...)
	return append(evidence, cppNamespaceDataEvidence()...)
}
func connectCPPSourceNamespaceDeclarations(rows []backendCapability) {
	for i := range rows {
		switch rows[i].ID {
		case "direct-functions", "closures-function-values", "source-module-imports":
		default:
			continue
		}
		rows[i].Scope += cppNamespaceDeclarationsScope
		rows[i].Implementation = append(rows[i].Implementation, "frontend/cpp/namespace_declarations.cpp", "frontend/cpp/namespace_declarations.hpp", "frontend/cpp/namespace_lookup.cpp", "frontend/cpp/namespace_lookup.hpp", "frontend/cpp/namespace_aliases.cpp", "frontend/cpp/namespace_alias_binding.cpp", "frontend/cpp/namespace_aliases.hpp", "frontend/cpp/namespace_data_tokens.cpp", "frontend/cpp/namespace_data_tokens.hpp", "frontend/cpp/module_resolution.cpp", "frontend/cpp/type_aliases.cpp")
		rows[i].Evidence = append(rows[i].Evidence, cppNamespaceDeclarationsEvidence()...)
	}
}
