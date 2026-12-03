package main

func connectCPPSourceTupleAliases(rows []backendCapability) {
	for i := range rows {
		switch rows[i].ID {
		case "named-types", "multiple-results", "aggregates", "maps", "slices", "direct-functions",
			"source-module-imports", "portable-generics", "closures-function-values", "methods", "cpp-freestanding":
		default:
			continue
		}
		rows[i].Scope += " Transparent positional tuple aliases support module-level forward dependencies, nested fixed/owning arrays, records and callback signatures, imported names, namespace-qualified use and re-exports. Function/block-local aliases retain constrained generic copy checks and lexical shadowing. A shared token lookahead distinguishes top-level tuple commas from commas inside generic arguments, callbacks, records or constant array extents; aliases and direct annotations share canonical positional field naming. Trailing commas and explicit singleton tuples [T,] compose within the 64-element bound. A handwritten Go comparison covers twelve scalar families with complete tuple/array/Map contents, exact float bits, class getter/method effects, eight shape cases, normal errors and freestanding scalar tuples."
		rows[i].Implementation = append(rows[i].Implementation,
			"frontend/cpp/tuple_types.cpp", "frontend/cpp/tuple_types.hpp",
			"frontend/cpp/type_aliases.cpp", "frontend/cpp/local_type_aliases.cpp",
			"frontend/cpp/parser.cpp", "frontend/cpp/records.cpp")
		rows[i].Evidence = append(rows[i].Evidence,
			backendEvidence{"internal/cppfrontendtest/tuple_alias_test.go", "TestCPPFrontendTupleAliasCLI"},
			backendEvidence{"internal/cppfrontendtest/tuple_alias_test.go", "TestCPPFrontendTupleAliases"},
			backendEvidence{"internal/cppfrontendtest/tuple_alias_test.go", "TestCPPFrontendTupleAliasEffects"},
			backendEvidence{"internal/cppfrontendtest/tuple_alias_test.go", "TestCPPFrontendTupleAliasFreestanding"},
			backendEvidence{"internal/cppfrontendtest/tuple_alias_validation_test.go", "TestCPPFrontendTupleAliasShapes"},
			backendEvidence{"internal/cppfrontendtest/tuple_alias_validation_test.go", "TestCPPFrontendTupleAliasRejections"},
			backendEvidence{"internal/cppfrontendtest/tuple_alias_validation_test.go", "TestCPPFrontendTupleAliasCompilerMemory"})
	}
}
