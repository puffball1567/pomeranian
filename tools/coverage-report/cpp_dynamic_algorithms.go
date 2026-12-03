package main

const cppDynamicAlgorithmScope = " Hosted scalar/string Array<T> values support nine synchronous callback operations: map, reduce/reduceRight, every/some, findIndex/findLastIndex, countIf and forEach. Input snapshots, by-value typed elements (including materialized boolean proxies), optional int64 indices, immutable nonescaping captures, left-to-right source/callback-environment/eager-seed evaluation and exact short-circuit/reverse traversal are preserved. map may change to another supported scalar/string element type; accumulators use supported copyable concrete values. Callbacks require a structural non-null proof from function references, non-null select branches or a proven coalescing fallback; unproven/null callbacks are diagnostics, including for empty input. No algorithm-specific null trap, escaping iterator, shared backing or public vector ABI is introduced."

func cppDynamicAlgorithmSourceEvidence() []backendEvidence {
	return []backendEvidence{{"internal/cppfrontendtest/dynamic_algorithms_test.go", "TestCPPFrontendDynamicAlgorithms"}}
}

func cppDynamicAlgorithmEvidence() []backendEvidence {
	return append([]backendEvidence{
		{"kir/dynamic_algorithms_test.go", "TestDynamicAlgorithmsValidationAndEmission"},
		{"kir/dynamic_algorithms_test.go", "TestDynamicAlgorithmCallbackProofAndStaging"},
		{"kir/dynamic_algorithms_ownership_test.go", "TestDynamicAlgorithmOwnershipBoundary"},
	}, cppDynamicAlgorithmSourceEvidence()...)
}

func connectCPPSourceDynamicAlgorithms(rows []backendCapability) {
	for i := range rows {
		if rows[i].ID != "slices" && rows[i].ID != "closures-function-values" {
			continue
		}
		rows[i].Scope += cppDynamicAlgorithmScope
		rows[i].Implementation = append(rows[i].Implementation, "frontend/cpp/dynamic_algorithms.cpp", "frontend/cpp/array_algorithms.cpp", "frontend/cpp/capture_lower.cpp")
		rows[i].Evidence = append(rows[i].Evidence, cppDynamicAlgorithmSourceEvidence()...)
	}
}

func connectCPPBackendDynamicAlgorithms(rows []backendCapability) {
	for i := range rows {
		if rows[i].ID != "slices" && rows[i].ID != "closures-function-values" {
			continue
		}
		rows[i].Scope += cppDynamicAlgorithmScope
		rows[i].Implementation = append(rows[i].Implementation, "kir/dynamic_algorithms.go", "kir/dynamic_algorithms_emit.go", "kir/array_algorithms.go")
		rows[i].Evidence = append(rows[i].Evidence, cppDynamicAlgorithmEvidence()...)
	}
}
