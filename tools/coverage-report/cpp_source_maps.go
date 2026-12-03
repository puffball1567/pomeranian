package main

func cppMapSourceEvidence() []backendEvidence {
	return []backendEvidence{
		{"internal/cppfrontendtest/maps_test.go", "TestCPPFrontendMapsDifferential"},
		{"internal/cppfrontendtest/maps_test.go", "TestCPPFrontendMapsNativeMemory"},
		{"internal/cppfrontendtest/maps_profiles_test.go", "TestCPPFrontendMapsProfiles"},
		{"internal/cppfrontendtest/maps_profiles_test.go", "TestCPPFrontendMapsTypeMatrix"},
		{"internal/cppfrontendtest/maps_validation_test.go", "TestCPPFrontendMapsRejections"},
		{"internal/cppfrontendtest/maps_validation_test.go", "TestCPPFrontendMapsCompilerMemory"},
		{"internal/cppfrontendtest/maps_library_test.go", "TestCPPFrontendMapsLibrary"},
		{"internal/cppfrontendtest/maps_library_test.go", "TestCPPFrontendMapsLibraryRejections"},
		{"internal/cppfrontendtest/maps_growth_test.go", "TestCPPFrontendMapsGrowth"},
	}
}
func connectCPPSourceMaps(rows []backendCapability) {
	for i := range rows {
		if rows[i].ID != "maps" {
			continue
		}
		rows[i].Status, rows[i].SourceStatus = syntaxPartial, syntaxPartial
		rows[i].Scope = "Hosted independently owned Map<K,V> values with fixed-width integer/boolean/string/scoped-native-enum keys or integer-constrained key parameters and integer/boolean/float32/float64/string values. new Map<K,V>(), transparent forward aliases, value copies, direct parameters/results, synchronous callbacks and private fixed-array/record storage. len, mapHas, checked mapGet returning {ok,value}, copy-producing mapSet/mapDelete, missing defaults and deletion of absent keys; operands evaluate once in source order. Scalar native/C ABI exports may use Maps privately. Handwritten Go equivalents clone tables explicitly instead of assuming Go map assignment semantics. The original 120 primitive key/value combinations execute through native memory tests; native enum key evidence is tracked separately."
		rows[i].Remaining = "Native Map iterators and deterministic/insertion ordering contracts, aggregate/callable/floating-point keys, nested/general value types, member/index syntax, shared identity and views, public native container ABI transport, module constants, capacity/reserve APIs, bounded/freestanding allocators, recoverable allocation failure and broader borrowing/copy optimization."
		rows[i].Implementation = []string{"frontend/cpp/maps.cpp", "frontend/cpp/parser.cpp", "frontend/cpp/type_aliases.cpp", "frontend/cpp/check.cpp", "frontend/cpp/lower.cpp", "frontend/cpp/strings.cpp", "frontend/cpp/arrays.cpp"}
		rows[i].Evidence = cppMapSourceEvidence()
	}
}
func connectCPPBackendMaps(rows []backendCapability) {
	for i := range rows {
		if rows[i].ID != "maps" {
			continue
		}
		rows[i].Status, rows[i].SourceStatus = syntaxPartial, syntaxUnsupported
		rows[i].Scope = "Hosted map:<integer|bool|string|native-enum|integer-parameter>:<scalar|string> KIR values lowered to std::unordered_map with RAII and independent value copies. Ordered operand staging, non-inserting lookup/has, O(1) size queries, safe read-only operand borrowing and whole-table self-set/self-delete reuse when later operands cannot observe the old binding or invoke unknown code. Missing lookups return {ok:false,value:default}; absent deletion is a no-op on an independent value. Recursive signatures require hosted memory; retained non-C++ output and public container ABI exposure are rejected."
		rows[i].Scope += cppEnumMapKeyScope + cppIntegerMapGenericScope
		rows[i].Remaining = "Retained Kinmokusei bridge connection, native Map iterators and deterministic/insertion order, general key/value shapes and floating keys, public ABI transport, bounded allocators/recoverable failure and broader copy elimination."
		rows[i].Implementation = []string{"kir/map.go", "kir/map_key.go", "kir/map_validate.go", "kir/map_emit.go", "kir/map_move.go", "kir/map_bulk.go", "kir/map_value_types.go", "kir/scalar_types.go", "kir/record_emit.go", "kir/owned.go", "kir/validate.go", "kir/emit_cpp.go", "kir/emit_cpp_expression.go"}
		rows[i].Evidence = append([]backendEvidence{{"kir/map_test.go", "TestMapValidationAndEmission"}, {"kir/map_test.go", "TestMapSignatureProfiles"}, {"kir/map_test.go", "TestMapStagingAndMoves"}}, cppMapSourceEvidence()...)
		rows[i].Evidence = append(rows[i].Evidence, backendEvidence{"kir/native_enum_map_keys_test.go", "TestNativeEnumMapKeyShapes"})
		rows[i].Evidence = append(rows[i].Evidence, cppEnumMapKeyEvidence()...)
		rows[i].Evidence = append(rows[i].Evidence, cppIntegerMapGenericEvidence()...)
		rows[i].Evidence = append(rows[i].Evidence, backendEvidence{"kir/integer_map_generics_test.go", "TestIntegerMapGenericShapes"})
	}
}
