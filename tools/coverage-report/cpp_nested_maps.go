package main

const cppNestedMapsScope = " Maps participate recursively in automatic value storage: Array<Map>, Map-valued Maps, fixed Map arrays, and generic records owning Maps retain independent copies and recursive defaults. Copyable Map-bearing values compose with checked access, flattening, callback map/filter/flatMap/fold/key sorting, generic checked results, scoped captures and capture-free Map-returning functions. Concrete key rules and noncomparability remain unchanged; resources, unproved generic leaves, excessive nesting, escaping bound captures and hosted values in the strict freestanding profile reject. A single recursive storage budget is retained through raw Map/array/record/function node parsing rather than restarting nested validators. Phantom generic type arguments also participate in frontend allocation-policy discovery."

func connectCPPNestedMaps(rows []backendCapability, source bool) {
	for i := range rows {
		switch rows[i].ID {
		case "maps", "arrays", "slices", "aggregates", "portable-generics", "closures-function-values":
		default:
			continue
		}
		rows[i].Scope += cppNestedMapsScope
		if source {
			rows[i].Implementation = append(rows[i].Implementation, "frontend/cpp/dynamic_array_elements.cpp", "frontend/cpp/generic_copy_values.cpp", "frontend/cpp/maps.cpp", "frontend/cpp/dynamic_arrays.cpp", "frontend/cpp/strings.cpp")
			rows[i].Evidence = append(rows[i].Evidence, backendEvidence{"internal/cppfrontendtest/nested_maps_test.go", "TestCPPFrontendNestedMaps"}, backendEvidence{"internal/cppfrontendtest/phantom_container_policies_test.go", "TestCPPFrontendPhantomContainerPolicies"})
			rows[i].Scope += " A 512-pair twelve-type handwritten-Go matrix observes five Map-owning records, seven full arrays of Maps, nine leaf Maps, two nested Maps and flags, preserving exact floating/string representations and key associations without imposing iteration order. Effect rows, unused type dependencies, phantom references and compiler-memory inputs check scope, defaults and cleanup."
		} else {
			rows[i].Implementation = append(rows[i].Implementation, "kir/dynamic_array_elements.go", "kir/storage_value_shapes.go", "kir/generic_copy_values.go", "kir/generic_loops.go", "kir/map.go")
			rows[i].Evidence = append(rows[i].Evidence, backendEvidence{"kir/nested_maps_test.go", "TestNestedMapCopyAndTransport"}, backendEvidence{"kir/nested_maps_test.go", "TestNestedMapStorageDepth"}, backendEvidence{"kir/nested_maps_test.go", "TestNestedMapDependencies"})
		}
	}
}
