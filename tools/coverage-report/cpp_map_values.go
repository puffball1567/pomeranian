package main

const cppMapValuesScope = " Map values accept recursively copyable fixed/owning arrays, records and nullable capture-free function values in addition to scalar/string values. Lookup defaults every nested leaf on absence; reads, updates, snapshots, entries, entry constructors, bulk construction and merging retain independent value storage. Keys follow the checked integer/boolean/string/native-enum policy, including integer-constrained parameters. Direct generic Map value signatures retain recursive copy bounds, inference, specialization and canonical transport; unproved values and resources reject even in empty or unused storage. Native record/array/vector/string/floating dependencies are discovered below Map signatures. Nested Maps and generic records containing Maps use the recursive value profile; iteration order remains unspecified."

func connectCPPMapValues(rows []backendCapability, source bool) {
	for i := range rows {
		switch rows[i].ID {
		case "maps", "arrays", "slices", "aggregates", "portable-generics", "closures-function-values":
		default:
			continue
		}
		rows[i].Scope += cppMapValuesScope
		if source {
			rows[i].Implementation = append(rows[i].Implementation, "frontend/cpp/maps.cpp", "frontend/cpp/dynamic_arrays.cpp", "frontend/cpp/generic_types.cpp", "frontend/cpp/generic_records.cpp", "frontend/cpp/lower.cpp")
			rows[i].Evidence = append(rows[i].Evidence, backendEvidence{"internal/cppfrontendtest/map_values_test.go", "TestCPPFrontendMapValues"})
			rows[i].Scope += " A 512-pair twelve-value-family handwritten-Go matrix observes twelve owning records, four dynamic rows, three fixed rows, flags/counts and nullable invocation. Separate 96-row tests cover every concrete key family, full associated array payloads and distinct function targets. Repeated effect rows, unused-signature native dependency probes and compiler-memory cases retain copy/default/profile behavior."
		} else {
			rows[i].Implementation = append(rows[i].Implementation, "kir/map.go", "kir/map_value_types.go", "kir/record_emit.go", "kir/scalar_types.go", "kir/dynamic_array.go", "kir/array.go")
			rows[i].Evidence = append(rows[i].Evidence, backendEvidence{"kir/map_value_types_test.go", "TestMapValueShapes"}, backendEvidence{"kir/map_value_types_test.go", "TestMapValueGenericProof"}, backendEvidence{"kir/map_value_types_test.go", "TestMapValueDependencyDiscovery"})
		}
	}
}
