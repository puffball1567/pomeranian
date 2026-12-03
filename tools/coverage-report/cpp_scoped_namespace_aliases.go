package main

const cppScopedNamespaceAliasesScope = " Namespace-local aliases resolve relative namespace paths against the nearest enclosing scope, including forward alias chains, reopened scopes and imported namespace subtrees. Qualified parent/root aliases expose scoped alias members without changing canonical KIR or automatic ownership. Combined root/scoped alias declarations share the 64-declaration and 8192-member-binding budgets. Recursive member views, collisions, hidden non-namespace targets and alias exports reject; general recursive namespace views and alias reopening remain separate work."

func cppScopedNamespaceAliasesEvidence() []backendEvidence {
	return []backendEvidence{
		{"internal/cppfrontendtest/scoped_namespace_aliases_test.go", "TestCPPFrontendScopedNamespaceAliases"},
		{"internal/cppfrontendtest/scoped_namespace_aliases_test.go", "TestCPPFrontendScopedNamespaceAliasCompositions"},
		{"internal/cppfrontendtest/scoped_namespace_aliases_reference_test.go", "TestCPPFrontendScopedNamespaceAliasesReference"},
		{"internal/cppfrontendtest/scoped_namespace_aliases_cli_test.go", "TestCPPFrontendScopedNamespaceAliasCLI"},
		{"internal/cppfrontendtest/scoped_namespace_aliases_cli_test.go", "TestCPPFrontendScopedNamespaceAliasFreestanding"},
		{"internal/cppfrontendtest/scoped_namespace_aliases_library_test.go", "TestCPPFrontendScopedNamespaceAliasLibrary"},
		{"internal/cppfrontendtest/scoped_namespace_aliases_validation_test.go", "TestCPPFrontendScopedNamespaceAliasRejections"},
		{"internal/cppfrontendtest/scoped_namespace_aliases_validation_test.go", "TestCPPFrontendScopedNamespaceAliasCompilerMemory"},
	}
}
