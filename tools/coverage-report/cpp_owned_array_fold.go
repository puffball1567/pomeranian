package main

func connectCPPSourceOwnedArrayFold(rows []backendCapability) {
	for i := range rows {
		switch rows[i].ID {
		case "slices", "automatic-ownership", "borrowing-aliases", "aggregates", "named-types", "source-module-imports", "closures-function-values":
		default:
			continue
		}
		rows[i].Scope += " arrayBoxReduce/arrayBoxReduceRight read-only borrow owner arrays, fold independent payload values into a mandatory copyable seed and return its exact accumulator type. Immutable saved callback pointers and const aliases retain the existing non-null proof across owner callback APIs. Fixed scalars, strings, records and copyable nested containers are accepted; owner/reference/capability accumulators remain rejected. Callbacks accept (accumulator,payload[,original int64 index]); inferred generic/overloaded callbacks, copyable method receivers, proven non-null fallbacks, independent captures, owning-record forwarding, temporary fields and modules reuse existing checks. Receiver/callback/capture snapshots precede eager seed evaluation; empty inputs return the independently materialized seed without invoking callbacks. Accumulators and payload snapshots are moved into each callback frame, with no owner transfer or algorithm buffer; reverse traversal decrements a proven nonzero cursor. Scalar probes require zero allocations/releases and exact visits/order; heap-owning values and callback bodies retain ordinary costs."
		rows[i].Implementation = append(rows[i].Implementation, "frontend/cpp/owned_arrays.cpp", "frontend/cpp/owned_array_callbacks.cpp", "frontend/cpp/array_algorithms.cpp", "frontend/cpp/array_callback_inference.cpp", "frontend/cpp/array_callback_overloads.cpp", "frontend/cpp/check.cpp", "frontend/cpp/call_expressions.hpp")
		rows[i].Evidence = append(rows[i].Evidence,
			backendEvidence{"internal/cppfrontendtest/owned_array_fold_test.go", "TestCPPFrontendOwnedArrayFold"},
			backendEvidence{"internal/cppfrontendtest/owned_array_fold_validation_test.go", "TestCPPFrontendOwnedArrayFoldShapes"},
			backendEvidence{"internal/cppfrontendtest/owned_array_fold_validation_test.go", "TestCPPFrontendOwnedArrayFoldRejections"},
			backendEvidence{"internal/cppfrontendtest/owned_array_fold_validation_test.go", "TestCPPFrontendOwnedArrayFoldCompilerMemory"},
			backendEvidence{"internal/cppfrontendtest/owned_array_fold_allocations_test.go", "TestCPPFrontendOwnedArrayFoldAllocations"})
	}
}
