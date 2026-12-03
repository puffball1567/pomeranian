package main

const cppNativeEnumScope = " Reviewed catalogs preserve scoped C++ enum identity, header and exact fixed integer representation through CppEnum, including named enum members, by-value calls and nonescaping scalar const-reference calls. enumValue and enumFromValue require the exact underlying type; all representable fixed-underlying values are valid, including unnamed values. Eight signed/unsigned widths compose with copies, record/fixed-array snapshots, iteration, comparisons and native effect sequencing in a 64×179 handwritten-Go matrix. Native compilation rejects unscoped types, representation mismatches and unreviewed ADL comparison overloads. This does not add source enum declarations, unscoped enum semantics or public native-enum ABI." + cppEnumDiscoveryScope + cppEnumOperationsScope + cppNativeTypeModuleScope + cppEnumContainerScope + cppEnumOrderingScope + cppEnumMapKeyScope + cppEnumFlagsScope + cppEnumOwnerScope + cppEnumLifetimeScope + cppEnumBitScope

func cppNativeEnumEvidence() []backendEvidence {
	result := append([]backendEvidence{
		{"internal/cppfrontendtest/native_enums_test.go", "TestCPPFrontendNativeEnums"},
		{"internal/cppfrontendtest/native_enums_validation_test.go", "TestCPPFrontendNativeEnumsRejections"},
		{"internal/cppfrontendtest/native_enums_validation_test.go", "TestCPPFrontendNativeEnumsCompilerMemory"},
		{"internal/cppfrontendtest/native_enums_integration_test.go", "TestCPPFrontendNativeEnumsModules"},
		{"internal/cppfrontendtest/native_enums_integration_test.go", "TestCPPFrontendNativeEnumsLibrary"},
		{"internal/cppfrontendtest/native_enums_integration_test.go", "TestCPPFrontendNativeEnumsCLI"},
		{"internal/cppfrontendtest/native_enums_traits_test.go", "TestCPPFrontendNativeEnumsTraits"},
		{"internal/cppfrontendtest/native_enums_traits_test.go", "TestCPPFrontendNativeEnumsLaterHeader"},
		{"internal/cppfrontendtest/native_enums_layout_test.go", "TestCPPFrontendNativeEnumsLayoutOnly"},
	}, cppEnumDiscoveryEvidence()...)
	result = append(result, cppEnumOperationsEvidence()...)
	result = append(result, cppNativeTypeModuleEvidence()...)
	result = append(result, cppEnumContainerEvidence()...)
	result = append(result, cppEnumOrderingEvidence()...)
	result = append(result, cppEnumMapKeyEvidence()...)
	result = append(result, cppEnumFlagsEvidence()...)
	result = append(result, cppEnumOwnerEvidence()...)
	result = append(result, cppEnumLifetimeEvidence()...)
	return append(result, cppEnumBitEvidence()...)
}

func connectCPPSourceNativeEnums(rows []backendCapability) {
	for i := range rows {
		if rows[i].ID != "cpp-foreign-functions" {
			continue
		}
		rows[i].Scope += cppNativeEnumScope
		rows[i].Implementation = append(rows[i].Implementation, "frontend/cpp/native_enums.cpp", "frontend/cpp/native_enums.hpp", "frontend/cpp/native_enum_flags.cpp")
		rows[i].Implementation = append(rows[i].Implementation, "internal/cppbindings/discovery_enums.go")
		rows[i].Evidence = append(rows[i].Evidence, cppNativeEnumEvidence()...)
	}
}
