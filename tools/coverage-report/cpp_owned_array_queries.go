package main

func connectCPPSourceOwnedArrayQueries(rows []backendCapability) {
	for i := range rows {
		switch rows[i].ID {
		case "slices", "automatic-ownership", "borrowing-aliases", "aggregates", "named-types", "source-module-imports", "closures-function-values":
		default:
			continue
		}
		rows[i].Scope += " arrayBoxFindIndex/arrayBoxFindLastIndex and arrayBoxSome/arrayBoxEvery read-only borrow owner arrays and short-circuit on an independent scalar/string payload predicate, optionally with its original int64 index. Forward scans visit increasing indices; last-index scans visit decreasing indices without unsigned underflow. Absent searches return -1, empty some returns false and empty every returns true, without predicate invocation. Const receivers, generic/overloaded callbacks, method receivers, proven non-null fallbacks, independent const captures, owning-record fields, temporary receivers and source modules reuse synchronous callback validation. No owner movement, payload mutation, vector replacement or algorithm workspace is required; callback and heap-owning payload/capture copies retain their normal costs."
		rows[i].Implementation = append(rows[i].Implementation, "frontend/cpp/owned_arrays.cpp", "frontend/cpp/owned_array_callbacks.cpp", "frontend/cpp/call_expressions.hpp")
		rows[i].Evidence = append(rows[i].Evidence,
			backendEvidence{"internal/cppfrontendtest/owned_array_queries_test.go", "TestCPPFrontendOwnedArrayQueries"},
			backendEvidence{"internal/cppfrontendtest/owned_array_queries_validation_test.go", "TestCPPFrontendOwnedArrayQueryShapes"},
			backendEvidence{"internal/cppfrontendtest/owned_array_queries_validation_test.go", "TestCPPFrontendOwnedArrayQueryRejections"},
			backendEvidence{"internal/cppfrontendtest/owned_array_queries_validation_test.go", "TestCPPFrontendOwnedArrayQueryCompilerMemory"},
			backendEvidence{"internal/cppfrontendtest/owned_array_queries_allocations_test.go", "TestCPPFrontendOwnedArrayQueryAllocations"})
	}
}
