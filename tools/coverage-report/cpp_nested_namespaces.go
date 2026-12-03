package main

const cppNestedNamespacesScope = " Nested namespace blocks and dotted declarations compose up to 16 scope components. Parent function lookup prefers the nearest declaration; qualified child/sibling paths resolve relative to the enclosing scope. Reopening retains identities across nested and dotted spellings. Explicit qualified child lookup does not inherit parent functions. Local values/captures retain shadowing; child namespace names reject value/type-parameter collisions. Existing scalar freestanding and independent source-module/public-wrapper profiles compose without runtime namespace state."

func cppNestedNamespacesEvidence() []backendEvidence {
	return []backendEvidence{
		{"internal/cppfrontendtest/nested_namespaces_test.go", "TestCPPFrontendNestedNamespaces"},
		{"internal/cppfrontendtest/nested_namespaces_test.go", "TestCPPFrontendNestedNamespaceLookup"},
		{"internal/cppfrontendtest/nested_namespaces_reference_test.go", "TestCPPFrontendNestedNamespacesReference"},
		{"internal/cppfrontendtest/nested_namespaces_cli_test.go", "TestCPPFrontendNestedNamespaceCLI"},
		{"internal/cppfrontendtest/nested_namespaces_cli_test.go", "TestCPPFrontendNestedNamespaceFreestanding"},
		{"internal/cppfrontendtest/nested_namespaces_library_test.go", "TestCPPFrontendNestedNamespaceLibrary"},
		{"internal/cppfrontendtest/nested_namespaces_validation_test.go", "TestCPPFrontendNestedNamespaceRejections"},
		{"internal/cppfrontendtest/nested_namespaces_validation_test.go", "TestCPPFrontendNestedNamespaceCompilerMemory"},
	}
}
