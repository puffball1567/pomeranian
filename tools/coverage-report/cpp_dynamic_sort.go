package main

const cppDynamicSortScope = " Dynamic scalar/string arrays also support two stable ordering operations: toSorted(values, comparator) and toSortedBy(values, key). Comparators take two elements and return a signed fixed-width integer; bounded index-run merging never passes user ordering to std::sort and progresses even for contradictory/stateful results. Keys are cached exactly once per element in original order, accept eight integer widths, boolean or string and optionally receive the original int64 index. Input snapshots, immutable captures, proven non-null callbacks, typed boolean materialization and automatic RAII cleanup are preserved. Size-relative run boundaries and checked width doubling avoid unsigned endpoint overflow. Floating keys, public vector ABI and bounded allocation remain unimplemented."

func cppDynamicSortSourceEvidence() []backendEvidence {
	return []backendEvidence{{"internal/cppfrontendtest/dynamic_sort_test.go", "TestCPPFrontendDynamicSort"}}
}

func connectCPPSourceDynamicSort(rows []backendCapability) {
	for i := range rows {
		if rows[i].ID != "slices" && rows[i].ID != "closures-function-values" {
			continue
		}
		rows[i].Scope += cppDynamicSortScope
		rows[i].Implementation = append(rows[i].Implementation, "frontend/cpp/dynamic_algorithms.cpp", "frontend/cpp/capture_lower.cpp")
		rows[i].Evidence = append(rows[i].Evidence, cppDynamicSortSourceEvidence()...)
	}
}

func connectCPPBackendDynamicSort(rows []backendCapability) {
	for i := range rows {
		if rows[i].ID != "slices" && rows[i].ID != "closures-function-values" {
			continue
		}
		rows[i].Scope += cppDynamicSortScope
		rows[i].Implementation = append(rows[i].Implementation, "kir/dynamic_sort_emit.go", "kir/dynamic_algorithms.go", "kir/dynamic_algorithms_emit.go")
		rows[i].Evidence = append(rows[i].Evidence, backendEvidence{"kir/dynamic_sort_test.go", "TestDynamicSortValidationAndEmission"}, backendEvidence{"kir/dynamic_sort_test.go", "TestDynamicSortOwnershipBoundary"})
		rows[i].Evidence = append(rows[i].Evidence, cppDynamicSortSourceEvidence()...)
	}
}
