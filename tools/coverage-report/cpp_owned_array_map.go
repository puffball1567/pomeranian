package main

func connectCPPSourceOwnedArrayMap(rows []backendCapability) {
	for i := range rows {
		switch rows[i].ID {
		case "slices", "automatic-ownership", "borrowing-aliases", "aggregates", "named-types", "source-module-imports", "closures-function-values":
		default:
			continue
		}
		rows[i].Scope += " arrayBoxMap/arrayBoxFlatMap read-only borrow owner arrays and produce independent copyable Array values without cloning Box handles. Map supports scalar/string/record/nested-container results; flatMap flattens exactly one fixed/dynamic chunk level and preserves callback/element order. Generic/overloaded callbacks, saved immutable pointers/const aliases, copyable method receivers, proven non-null fallbacks, independent captures, owning-record forwarding, temporary fields and modules reuse existing checks. Owner/reference/capability results and environments remain rejected. Exactly one callback runs per original payload/index, including fixed-empty chunks; empty input stages operands but invokes no callback. Map reserves its result once; fixed nonempty flatMap chunks reserve with overflow-guarded multiplication, then move private chunk elements. Dynamic chunks retain one-pass evaluation and ordinary vector growth. Scalar probes require only the final result allocation, and long-string probes reject intermediate buffer copies; nested output mutation cannot alter the owners."
		rows[i].Implementation = append(rows[i].Implementation, "frontend/cpp/owned_arrays.cpp", "frontend/cpp/owned_array_callbacks.cpp", "frontend/cpp/call_expressions.hpp")
		rows[i].Evidence = append(rows[i].Evidence,
			backendEvidence{"internal/cppfrontendtest/owned_array_map_test.go", "TestCPPFrontendOwnedArrayMap"},
			backendEvidence{"internal/cppfrontendtest/owned_array_map_validation_test.go", "TestCPPFrontendOwnedArrayMapShapes"},
			backendEvidence{"internal/cppfrontendtest/owned_array_map_validation_test.go", "TestCPPFrontendOwnedArrayMapRejections"},
			backendEvidence{"internal/cppfrontendtest/owned_array_map_validation_test.go", "TestCPPFrontendOwnedArrayMapCompilerMemory"},
			backendEvidence{"internal/cppfrontendtest/owned_array_map_allocations_test.go", "TestCPPFrontendOwnedArrayMapAllocations"})
	}
}
