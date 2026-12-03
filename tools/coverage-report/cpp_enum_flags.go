package main

const cppEnumFlagsScope = " Explicit enumOr/enumAnd/enumXor/enumNot/enumWithout/enumHasAll/enumHasAny APIs preserve one concrete scoped enum identity across all eight fixed underlying integer widths. They operate on unsigned underlying bits, reconstruct signed representations exactly, stage operands once in source order and bypass header-defined bitwise operators. Distinct enums/integers cannot mix. Zero masks, high bits, unnamed patterns, aggregates, callbacks, maps, modules and owner/native effect factories retain their checked contracts; source enum declarations and implicit native operator binding remain outside this slice."

func cppEnumFlagsEvidence() []backendEvidence {
	return []backendEvidence{
		{"internal/cppfrontendtest/native_enum_flags_allocations_test.go", "TestCPPFrontendNativeEnumFlagsAllocations"},
		{"internal/cppfrontendtest/native_enum_flags_test.go", "TestCPPFrontendNativeEnumFlags"},
		{"internal/cppfrontendtest/native_enum_flags_test.go", "TestCPPFrontendNativeEnumFlagsTransport"},
		{"internal/cppfrontendtest/native_enum_flags_operators_test.go", "TestCPPFrontendNativeEnumFlagsOperators"},
		{"internal/cppfrontendtest/native_enum_flags_validation_test.go", "TestCPPFrontendNativeEnumFlagsShapes"},
		{"internal/cppfrontendtest/native_enum_flags_validation_test.go", "TestCPPFrontendNativeEnumFlagsRejections"},
		{"internal/cppfrontendtest/native_enum_flags_validation_test.go", "TestCPPFrontendNativeEnumFlagsCompilerMemory"},
	}
}
