package main

const cppIntegerMapGenericScope = " Integer-, signedInteger- and unsignedInteger-constrained parameters may be managed Map keys. Key and value substitution, inference, dependent defaults and typed generic function references preserve both parameters through reexports, record results and nested storage. Unproven/comparable/ordered/number/floating key parameters remain rejected even in unused declarations. Default fixed/dynamic sorting accepts integer-constrained elements using the enclosing function proof. Eight integer widths compare 64×320 observations with handwritten Go; generated programs and valid/invalid compiler graphs receive current-source Koichiro, ASan/UBSan and full Valgrind checks. This adds no generic bool/string/enum key constraint, public container ABI, runtime boxing or bounded allocator."

func cppIntegerMapGenericEvidence() []backendEvidence {
	return []backendEvidence{
		{"internal/cppfrontendtest/integer_map_generics_integration_test.go", "TestCPPFrontendIntegerMapGenericsCLI"},
		{"internal/cppfrontendtest/integer_map_generics_integration_test.go", "TestCPPFrontendIntegerMapGenericsEffects"},
		{"internal/cppfrontendtest/integer_map_generics_test.go", "TestCPPFrontendIntegerMapGenerics"},
		{"internal/cppfrontendtest/integer_map_generics_validation_test.go", "TestCPPFrontendIntegerMapGenericsRejections"},
		{"internal/cppfrontendtest/integer_map_generics_validation_test.go", "TestCPPFrontendIntegerMapGenericsCompilerMemory"},
		{"internal/cppfrontendtest/integer_map_generics_validation_test.go", "TestCPPFrontendIntegerMapGenericsBoundaries"},
	}
}
func connectCPPSourceIntegerMapGenerics(rows []backendCapability) {
	for i := range rows {
		if rows[i].ID != "maps" && rows[i].ID != "portable-generics" && rows[i].ID != "arrays" && rows[i].ID != "slices" {
			continue
		}
		rows[i].Scope += cppIntegerMapGenericScope
		rows[i].Implementation = append(rows[i].Implementation, "frontend/cpp/map_types.cpp", "frontend/cpp/generic_types.cpp", "frontend/cpp/lower.cpp")
		rows[i].Evidence = append(rows[i].Evidence, cppIntegerMapGenericEvidence()...)
	}
}
