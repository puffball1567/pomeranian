package main

const cppEnumMapKeyScope = " Scoped native enums are concrete managed Map keys, retaining canonical header/symbol/representation identity through type imports, generic value wrappers and nested owning storage. Key framing preserves the original primitive Map encoding and handles colons inside native enum descriptors without resetting storage-depth budgets. C++ uses enum-typed keys with dedicated underlying-integer hash/equality policies, bypassing specialized std::hash<Enum>/std::equal_to<Enum>. Eight representations compare 64×456 observations with handwritten Go, including narrowed duplicate keys, missing defaults, sorted snapshots, entry/bulk construction, merge, snapshot iteration, nested records/maps/callbacks and six native effect calls per input. Deleted native hook specializations still compile and execute through the managed policy. Non-integer symbolic/floating/aggregate/resource keys, native STL marshalling, public container ABI and bounded/freestanding storage remain excluded."

func cppEnumMapKeyEvidence() []backendEvidence {
	return []backendEvidence{
		{"internal/cppfrontendtest/enum_map_keys_test.go", "TestCPPFrontendEnumMapKeys"},
		{"internal/cppfrontendtest/enum_map_keys_validation_test.go", "TestCPPFrontendEnumMapKeysRejections"},
		{"internal/cppfrontendtest/enum_map_keys_validation_test.go", "TestCPPFrontendEnumMapKeysCompilerMemory"},
		{"internal/cppfrontendtest/enum_map_keys_validation_test.go", "TestCPPFrontendEnumMapKeysABIBoundaries"},
		{"internal/cppfrontendtest/enum_map_keys_integration_test.go", "TestCPPFrontendEnumMapKeysCLI"},
		{"internal/cppfrontendtest/enum_map_keys_integration_test.go", "TestCPPFrontendEnumMapKeysNativePolicy"},
		{"internal/cppfrontendtest/enum_map_keys_integration_test.go", "TestCPPFrontendEnumMapKeysTypeOnly"},
		{"internal/cppfrontendtest/enum_map_keys_integration_test.go", "TestCPPFrontendEnumMapKeysLibrary"},
		{"internal/cppfrontendtest/enum_map_keys_integration_test.go", "TestCPPFrontendEnumMapKeysGuards"},
	}
}

func connectCPPSourceEnumMapKeys(rows []backendCapability) {
	for i := range rows {
		if rows[i].ID != "maps" && rows[i].ID != "slices" {
			continue
		}
		rows[i].Scope += cppEnumMapKeyScope
		rows[i].Implementation = append(rows[i].Implementation, "frontend/cpp/map_types.cpp", "frontend/cpp/dynamic_array_elements.cpp")
		rows[i].Evidence = append(rows[i].Evidence, cppEnumMapKeyEvidence()...)
	}
}
