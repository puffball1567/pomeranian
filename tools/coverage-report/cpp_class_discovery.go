package main

const cppClassDiscoveryScope = " Clang discovers explicitly selected public constructors, const/mutable methods and static value functions of supported native classes. Existing inline move-only owners receive generated constructor/borrow/mutable-borrow contracts; C++ verifies copy prohibition, nonthrowing moves/destruction and exact callable signatures. Copy/move special members remain compiler-managed. Constructor/argument and const/mutable receiver overload selections are explicit. A nothrow heap-backed counter compares 64×16 values/resource-lifetime observations with independent Go, including moves, replacement, scoped and discarded temporaries, modules, separate native clients and automatic final cleanup. Namespace-filtered AST queries avoid unrelated standard-library definitions under a shared byte/deadline budget; global C linkage is checked by Clang redeclaration rather than mangling heuristics. This does not add general class layouts, inherited/template member discovery, public owner ABI, dot-call syntax or inferred noescape safety."

func cppClassDiscoveryEvidence() []backendEvidence {
	return []backendEvidence{
		{"internal/cppfrontendtest/class_discovery_test.go", "TestCPPFrontendClassDiscovery"},
		{"internal/cppfrontendtest/class_discovery_library_test.go", "TestCPPFrontendClassDiscoveryLibrary"},
		{"internal/cppfrontendtest/class_discovery_modules_test.go", "TestCPPFrontendClassDiscoveryModules"},
		{"internal/cppfrontendtest/class_discovery_cli_test.go", "TestCPPFrontendClassDiscoveryCLI"},
		{"internal/cppfrontendtest/class_discovery_example_test.go", "TestCPPFrontendClassDiscoveryExample"},
		{"internal/cppfrontendtest/class_discovery_validation_test.go", "TestCPPFrontendClassDiscoveryRejections"},
		{"internal/cppfrontendtest/class_discovery_validation_test.go", "TestCPPFrontendClassDiscoveryCompilerMemory"},
	}
}

func connectCPPSourceClassDiscovery(rows []backendCapability) {
	for i := range rows {
		if rows[i].ID != "cpp-foreign-objects" && rows[i].ID != "cpp-foreign-functions" {
			continue
		}
		rows[i].Scope += cppClassDiscoveryScope
		rows[i].Implementation = append(rows[i].Implementation, "internal/cppbindings/discovery_classes.go", "internal/cppbindings/discovery_queries.go", "internal/cppbindings/discovery_query_linkage.go")
		rows[i].Evidence = append(rows[i].Evidence, cppClassDiscoveryEvidence()...)
	}
}
