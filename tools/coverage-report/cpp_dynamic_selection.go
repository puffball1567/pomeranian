package main

const cppDynamicSelectionScope = " Dynamic scalar/string Array<T> values additionally support five selection operations: filter, find/findLast and findOr/findLastOr. Stable filtering visits every element and grows result storage only for matches; value search short-circuits in traversal order with original indices. find/findLast return independent checked {ok,value} copies, with a default value on a miss; findOr/findLastOr evaluate an exactly typed fallback eagerly after the callback environment. Input snapshots, immutable captures, materialized boolean elements, structural non-null callback proof and conservative owner-effect checks remain mandatory. These are automatic RAII value APIs, not shared views, public vector ABI or bounded-allocation contracts."

func cppDynamicSelectionSourceEvidence() []backendEvidence {
	return []backendEvidence{{"internal/cppfrontendtest/dynamic_algorithms_selection_test.go", "TestCPPFrontendDynamicSelection"}}
}

func connectCPPSourceDynamicSelection(rows []backendCapability) {
	for i := range rows {
		if rows[i].ID != "slices" && rows[i].ID != "closures-function-values" {
			continue
		}
		rows[i].Scope += cppDynamicSelectionScope
		rows[i].Implementation = append(rows[i].Implementation, "frontend/cpp/dynamic_algorithms.cpp", "frontend/cpp/array_algorithms.cpp", "frontend/cpp/array_find.cpp", "frontend/cpp/check.cpp", "frontend/cpp/call_expressions.hpp")
		rows[i].Evidence = append(rows[i].Evidence, cppDynamicSelectionSourceEvidence()...)
	}
}

func connectCPPBackendDynamicSelection(rows []backendCapability) {
	for i := range rows {
		if rows[i].ID != "slices" && rows[i].ID != "closures-function-values" {
			continue
		}
		rows[i].Scope += cppDynamicSelectionScope
		rows[i].Implementation = append(rows[i].Implementation, "kir/dynamic_selection_emit.go", "kir/dynamic_algorithms.go", "kir/array_algorithms.go")
		rows[i].Evidence = append(rows[i].Evidence,
			backendEvidence{"kir/dynamic_selection_test.go", "TestDynamicSelectionValidationAndEmission"},
			backendEvidence{"kir/dynamic_selection_test.go", "TestDynamicSelectionOwnershipBoundary"})
		rows[i].Evidence = append(rows[i].Evidence, cppDynamicSelectionSourceEvidence()...)
	}
}
