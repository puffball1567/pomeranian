package main

func connectCPPSourceReferences(rows []backendCapability) {
	for i := range rows {
		if rows[i].ID != "pointers-nullability" {
			continue
		}
		rows[i].Status, rows[i].SourceStatus = syntaxPartial, syntaxPartial
		rows[i].Scope = "Hosted Ref<T> is an optional read-only observation of an existing scalar Box, covering boolean, eight fixed-width integer types, float32 and float64. boxRef preserves storage identity without allocation; contextual null, refHas/null equality, checked refRead {ok,value} results, identity comparison, const reference copies and direct/imported parameter forwarding work. Lexical origin tracking rejects owner mutation, replacement or transfer while a stored observation lives. Temporary observations end at the call/expression; inner-block observations end at block exit. Native execution, handwritten Go pointer comparisons, private scalar C++/C library use and compiler memory checks exercise the connection."
		rows[i].Remaining = "Mutable references, aggregate/array/native object projections, stack/native-address references, reference results and aggregate/container/callback storage, general lifetime inference and rebind/conditional/backedge joins, raw pointer arithmetic and public/native reference ABI. Lifetimes remain lexical; last-use shortening is not implemented."
		rows[i].Implementation = []string{"frontend/cpp/safe_references.cpp", "frontend/cpp/safe_references.hpp", "frontend/cpp/parser.cpp", "frontend/cpp/type_aliases.cpp", "frontend/cpp/check.cpp", "frontend/cpp/lower.cpp", "frontend/cpp/capture_environments.cpp"}
		rows[i].Evidence = []backendEvidence{
			{"internal/cppfrontendtest/scalar_references_test.go", "TestCPPFrontendScalarReferencesDifferential"},
			{"internal/cppfrontendtest/scalar_references_test.go", "TestCPPFrontendScalarReferencesPayloadWidths"},
			{"internal/cppfrontendtest/scalar_references_validation_test.go", "TestCPPFrontendScalarReferencesRejections"},
			{"internal/cppfrontendtest/scalar_references_validation_test.go", "TestCPPFrontendScalarReferencesCompilerMemory"},
			{"internal/cppfrontendtest/scalar_references_integration_test.go", "TestCPPFrontendScalarReferencesModules"},
			{"internal/cppfrontendtest/scalar_references_integration_test.go", "TestCPPFrontendScalarReferencesLibrary"},
			{"internal/cppfrontendtest/scalar_references_integration_test.go", "TestCPPFrontendScalarReferencesLibraryRejections"},
		}
	}
}
