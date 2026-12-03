package main

func connectCPPSourceOwnedValues(rows []backendCapability) {
	for i := range rows {
		if rows[i].ID != "automatic-ownership" {
			continue
		}
		rows[i].Status, rows[i].SourceStatus = syntaxPartial, syntaxPartial
		rows[i].Scope = "Hosted Box<T> owns one concrete fixed-width integer, boolean, float32 or float64. Structural records can store direct Box fields alongside copyable scalar/string/fixed-array data. Construction consumes field owners in source order; implicit whole-record moves, inferred read-only borrowing/consumption, field read-borrows, returns, reassignment, lexical/early-return cleanup and live-path if/else joins work without user free/delete or move annotations. Source imports and private ownership behind scalar C++/C public APIs are exercised. Handwritten Go oracles, nine integer/boolean payload types and an independent native order trace check the source-to-KIR-to-C++ connection."
		rows[i].Remaining = "Nested owning records, arrays/containers of owners, field extraction/partial moves and field writes, arbitrary resource payloads/destructors, mutable aggregate/escaping reference borrows, owner callbacks/generic specializations/conditional expressions, loop/switch ownership joins, native/public owner ABI and bounded allocator profiles."
		rows[i].Implementation = []string{"frontend/cpp/owned_values.cpp", "frontend/cpp/records.cpp", "frontend/cpp/arrays.cpp", "frontend/cpp/parser.cpp", "frontend/cpp/check.cpp", "frontend/cpp/lower.cpp"}
		rows[i].Evidence = []backendEvidence{
			{"internal/cppfrontendtest/owned_values_test.go", "TestCPPFrontendOwnedValuesDifferential"},
			{"internal/cppfrontendtest/owned_values_test.go", "TestCPPFrontendOwnedValuesRejections"},
			{"internal/cppfrontendtest/owned_values_memory_test.go", "TestCPPFrontendOwnedValuesCompilerMemory"},
			{"internal/cppfrontendtest/owned_values_integration_test.go", "TestCPPFrontendOwnedValuesModules"},
			{"internal/cppfrontendtest/owned_values_integration_test.go", "TestCPPFrontendOwnedValuesLibrary"},
			{"internal/cppfrontendtest/owned_values_integration_test.go", "TestCPPFrontendOwnedValuesLibraryRejections"},
			{"internal/cppfrontendtest/owned_values_selectors_test.go", "TestCPPFrontendOwnedValuesSelectorTemporaries"},
			{"internal/cppfrontendtest/owned_records_test.go", "TestCPPFrontendOwnedRecordsDifferential"},
			{"internal/cppfrontendtest/owned_records_validation_test.go", "TestCPPFrontendOwnedRecordsRejections"},
			{"internal/cppfrontendtest/owned_records_validation_test.go", "TestCPPFrontendOwnedRecordsCompilerMemory"},
			{"internal/cppfrontendtest/owned_records_integration_test.go", "TestCPPFrontendOwnedRecordsModules"},
			{"internal/cppfrontendtest/owned_records_integration_test.go", "TestCPPFrontendOwnedRecordsLibrary"},
			{"internal/cppfrontendtest/owned_records_integration_test.go", "TestCPPFrontendOwnedRecordsLibraryRejections"},
			{"internal/cppfrontendtest/owned_records_order_test.go", "TestCPPFrontendOwnedRecordsEvaluationOrder"},
			{"internal/cppfrontendtest/owned_records_widths_test.go", "TestCPPFrontendOwnedRecordsPayloadWidths"},
		}
	}
}
