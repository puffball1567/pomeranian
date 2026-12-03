package main

const cppDynamicAggregateScope = " Concrete structural record and fixed-array payloads may recursively contain the twelve integer/boolean/float/string leaves in hosted Array<T>. Independent copies preserve nested strings and floating bits; checked misses default every field, search uses recursive value equality (including IEEE NaN inequality), and typed map/filter/flatMap/key sorting compose without native references. Record dependencies and fixed-array preludes are discovered through dynamic payloads. Recursive owning containers, capture-free callable fields and constrained generic aggregates use independent copy/storage proofs. Move-only owners/references, capabilities, nominal payloads and implicit aggregate ordering remain unsupported."

const cppMapEntriesScope = " mapEntries(table) returns an independent unordered Array<{key:K,value:V}> with each key/value association preserved; mapFromEntries(entries) accepts exactly those two fields and constructs an independent Map with last-duplicate-key replacement in input order. Both unary inputs evaluate once; strings are copied and storage is released automatically. All 120 signatures have source/KIR/emission checks; the native differential matrix selects 21 profiles covering every ten key and twelve value families, not all 120 pairs. Copies, empty input, traversal/destructuring, callbacks, discard/guard calls, modules and private scalar C++/C exports compose. These copied entries are not live native Map iteration, ordered maps, public container ABI or bounded/recoverable allocation."

func connectCPPValueCollections(rows []backendCapability, source bool) {
	for i := range rows {
		if rows[i].ID != "slices" && rows[i].ID != "maps" {
			continue
		}
		rows[i].Scope += cppMapEntriesScope
		if rows[i].ID == "slices" {
			rows[i].Scope += cppDynamicAggregateScope
		}
		if source {
			rows[i].Implementation = append(rows[i].Implementation, "frontend/cpp/dynamic_array_elements.cpp", "frontend/cpp/map_entries.cpp", "frontend/cpp/dynamic_arrays.cpp", "frontend/cpp/maps.cpp", "frontend/cpp/check.cpp", "frontend/cpp/call_expressions.hpp")
		} else {
			rows[i].Implementation = append(rows[i].Implementation, "kir/dynamic_array_elements.go", "kir/map_entries.go", "kir/record_emit.go", "kir/array.go", "kir/map_emit.go", "kir/map_validate.go")
			rows[i].Evidence = append(rows[i].Evidence, backendEvidence{"kir/map_entries_test.go", "TestMapEntriesValidationAndEmission"}, backendEvidence{"kir/map_entries_test.go", "TestMapEntriesRejections"}, backendEvidence{"kir/dynamic_aggregate_test.go", "TestDynamicAggregateValidationAndEmission"}, backendEvidence{"kir/dynamic_aggregate_test.go", "TestDynamicAggregateDependencies"}, backendEvidence{"kir/dynamic_aggregate_test.go", "TestDynamicAggregateRejections"})
		}
		rows[i].Evidence = append(rows[i].Evidence, backendEvidence{"internal/cppfrontendtest/value_collections_test.go", "TestCPPFrontendValueCollections"})
	}
}
