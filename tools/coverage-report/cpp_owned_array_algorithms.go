package main

func connectCPPSourceOwnedAlgorithms(rows []backendCapability) {
	for i := range rows {
		switch rows[i].ID {
		case "slices", "automatic-ownership", "borrowing-aliases", "aggregates", "named-types", "source-module-imports", "closures-function-values":
		default:
			continue
		}
		rows[i].Scope += " Standard map/flatMap/reduce/reduceRight/findIndex/findLastIndex/some/every/countIf/forEach calls now dispatch by the checked input type to read-only owner-array payload algorithms. Explicit arrayBox APIs remain available; canonical KIR comparisons require the map/fold/query forms to lower identically. forEach/arrayBoxForEach accept nonthrowing void payload visitors with optional original int64 indices, read-only borrowing and existing non-null/copyable-capture rules. Input expressions are checked once before capture/generic lowering and retain runtime evaluation order. Ownership checks end transient factory borrows at emitted full-expression boundaries while retaining stable input borrows, transfer state, outer aliases and captures-before-seed order; temporary records, method receivers, nested calls, generic callbacks and modules share the path. Normal fixed/dynamic copyable arrays retain their existing snapshot behavior, and user-declared same-name functions are not intercepted. No implicit owner cloning is added for filter/toSorted. Integer visitor probes require zero allocations/releases, including captured callable/scalar environments, and exact once-per-element order."
		rows[i].Implementation = append(rows[i].Implementation, "frontend/cpp/owned_array_algorithms.cpp", "frontend/cpp/owned_array_algorithms.hpp", "frontend/cpp/check.cpp", "frontend/cpp/owned_array_callbacks.cpp", "frontend/cpp/owned_arrays.cpp", "frontend/cpp/call_expressions.hpp")
		rows[i].Evidence = append(rows[i].Evidence,
			backendEvidence{"internal/cppfrontendtest/owned_array_algorithms_test.go", "TestCPPFrontendOwnedAlgorithmsMap"},
			backendEvidence{"internal/cppfrontendtest/owned_array_algorithms_test.go", "TestCPPFrontendOwnedAlgorithmsFold"},
			backendEvidence{"internal/cppfrontendtest/owned_array_algorithms_test.go", "TestCPPFrontendOwnedAlgorithmsQueries"},
			backendEvidence{"internal/cppfrontendtest/owned_array_algorithms_test.go", "TestCPPFrontendOwnedAlgorithmsCanonicalIR"},
			backendEvidence{"internal/cppfrontendtest/owned_array_foreach_test.go", "TestCPPFrontendOwnedAlgorithmsForEach"},
			backendEvidence{"internal/cppfrontendtest/owned_array_foreach_allocations_test.go", "TestCPPFrontendOwnedAlgorithmsAllocations"},
			backendEvidence{"internal/cppfrontendtest/owned_array_algorithms_validation_test.go", "TestCPPFrontendOwnedAlgorithmsShapes"},
			backendEvidence{"internal/cppfrontendtest/owned_array_algorithms_validation_test.go", "TestCPPFrontendOwnedAlgorithmsRejections"},
			backendEvidence{"internal/cppfrontendtest/owned_array_algorithms_validation_test.go", "TestCPPFrontendOwnedAlgorithmsCompilerMemory"})
	}
}
