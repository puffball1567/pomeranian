package main

const cppNamespaceAliasesScope = " Root namespace aliases use namespace Short = Long.Path syntax. Forward references, transitive aliases, nested source paths and visible imported namespace subtrees retain the original functions/types/constants and existing private identities. Aliases preserve exact overload groups, generics, callbacks, automatic owners, source-module visibility, type-only filtering and scalar freestanding/native library profiles without runtime wrappers. Cycles, collisions, namespace-valued expressions and non-namespace targets reject. Alias exports, alias reopening and alias-local declarations remain separate work." + cppScopedNamespaceAliasesScope

func cppNamespaceAliasesEvidence() []backendEvidence {
	evidence := []backendEvidence{
		{"internal/cppfrontendtest/namespace_aliases_test.go", "TestCPPFrontendNamespaceAliases"},
		{"internal/cppfrontendtest/namespace_aliases_test.go", "TestCPPFrontendNamespaceAliasCompositions"},
		{"internal/cppfrontendtest/namespace_aliases_reference_test.go", "TestCPPFrontendNamespaceAliasesReference"},
		{"internal/cppfrontendtest/namespace_aliases_cli_test.go", "TestCPPFrontendNamespaceAliasCLI"},
		{"internal/cppfrontendtest/namespace_aliases_cli_test.go", "TestCPPFrontendNamespaceAliasFreestanding"},
		{"internal/cppfrontendtest/namespace_aliases_library_test.go", "TestCPPFrontendNamespaceAliasLibrary"},
		{"internal/cppfrontendtest/namespace_aliases_validation_test.go", "TestCPPFrontendNamespaceAliasRejections"},
		{"internal/cppfrontendtest/namespace_aliases_validation_test.go", "TestCPPFrontendNamespaceAliasCompilerMemory"},
	}
	return append(evidence, cppScopedNamespaceAliasesEvidence()...)
}
