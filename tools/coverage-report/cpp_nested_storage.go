package main

const cppNestedStorageScope = " Hosted owning arrays recursively store owning arrays, fixed arrays, structural records and capture-free function values over scalar/string leaves. Each nested symbolic leaf needs a numeric/ordered/comparable copy bound; root element parameters keep their existing policy. Copies, updates, map/filter/flatMap, key sorting, predicate search and extraction preserve independent inner values and automatic cleanup. Value includes/indexOf/lastIndexOf independently require recursive comparability, including in unused generic bodies; owning-container/function leaves remain excluded from equality. Resource owners, lexical references, maps, capabilities, complex element leaves, implicit aggregate ordering, public container ABI and freestanding allocation remain excluded. Storage traversal has a depth budget; flattening consumes exactly one callback result chunk."

func connectCPPNestedStorage(rows []backendCapability, source bool) {
	for i := range rows {
		switch rows[i].ID {
		case "slices", "aggregates", "portable-generics", "closures-function-values":
		default:
			continue
		}
		rows[i].Scope += cppNestedStorageScope
		if source {
			rows[i].Scope += " A 512-pair twelve-type handwritten-Go matrix compares twelve complete record arrays, six extracted records, eight nested-array collections, all projected values/presence flags, direct function-array fallback and fifteen metrics/status flags. Every boundary seed occurs in both operand positions; 256 seeded random pairs complement 256 boundary pairs. Exact floating bits and all string bytes are preserved. Sixteen effect rows require trace 12345/five calls when reached, zero otherwise. Twenty-four compiler inputs cover six accepted and eighteen normally rejected sources. Twelve additional reviewable boundary inputs cover three accepted and nine rejected compact-type, splice, capability, concrete-search and capturing-callable cases."
			rows[i].Implementation = append(rows[i].Implementation, "frontend/cpp/dynamic_array_elements.cpp", "frontend/cpp/dynamic_arrays.cpp", "frontend/cpp/dynamic_collections.cpp")
			rows[i].Evidence = append(rows[i].Evidence, backendEvidence{"internal/cppfrontendtest/all_array_storage_test.go", "TestCPPFrontendNestedStorage"}, backendEvidence{"internal/cppfrontendtest/nested_storage_boundaries_test.go", "TestCPPFrontendNestedStorageBoundaries"})
		} else {
			rows[i].Implementation = append(rows[i].Implementation, "kir/dynamic_array_elements.go", "kir/dynamic_array_generics.go", "kir/dynamic_collections.go", "kir/validate_expression.go")
			rows[i].Evidence = append(rows[i].Evidence, backendEvidence{"kir/dynamic_nested_storage_test.go", "TestDynamicNestedStorageAndTransport"}, backendEvidence{"kir/dynamic_nested_storage_test.go", "TestDynamicSearchComparabilityProof"})
		}
	}
}
