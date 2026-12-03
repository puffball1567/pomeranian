package main

const cppDynamicFlatMapScope = " Dynamic flatMap adds the seventeenth synchronous callback operation. Callbacks return a fixed 0..4096-element array or a dynamic array with a supported copyable value element, possibly changing element type. Each input element is visited once in original order; an optional int64 index denotes its original position. The callback's independent chunk is appended once and destroyed before the next invocation; empty chunks still execute the callback and do not force result capacity. Input snapshots, immutable captures, proven non-null callbacks, materialized boolean values, conservative owner checks and automatic RAII cleanup remain mandatory. Nested owning-array storage is checked independently; flattening consumes exactly one callback chunk. Explicit flat depth is a separate checked operation; flatMap still consumes one chunk. This does not enable resource elements, escaping references, public vector ABI or bounded/freestanding allocation."

func cppDynamicFlatMapSourceEvidence() []backendEvidence {
	return []backendEvidence{{"internal/cppfrontendtest/dynamic_flatmap_test.go", "TestCPPFrontendDynamicFlatMap"}}
}

func connectCPPSourceDynamicFlatMap(rows []backendCapability) {
	for i := range rows {
		if rows[i].ID != "slices" && rows[i].ID != "closures-function-values" {
			continue
		}
		rows[i].Scope += cppDynamicFlatMapScope
		rows[i].Implementation = append(rows[i].Implementation, "frontend/cpp/dynamic_algorithms.cpp", "frontend/cpp/check.cpp", "frontend/cpp/capture_lower.cpp")
		rows[i].Evidence = append(rows[i].Evidence, cppDynamicFlatMapSourceEvidence()...)
	}
}

func connectCPPBackendDynamicFlatMap(rows []backendCapability) {
	for i := range rows {
		if rows[i].ID != "slices" && rows[i].ID != "closures-function-values" {
			continue
		}
		rows[i].Scope += cppDynamicFlatMapScope
		rows[i].Implementation = append(rows[i].Implementation, "kir/dynamic_flatmap.go", "kir/dynamic_algorithms.go", "kir/array_algorithms.go")
		rows[i].Evidence = append(rows[i].Evidence, backendEvidence{"kir/dynamic_flatmap_test.go", "TestDynamicFlatMapValidationAndEmission"}, backendEvidence{"kir/dynamic_flatmap_test.go", "TestDynamicFlatMapOwnershipBoundary"})
		rows[i].Evidence = append(rows[i].Evidence, cppDynamicFlatMapSourceEvidence()...)
	}
}
