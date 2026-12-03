package main

const cppNativeFreeOperatorsScope = " Reviewed catalogs and Clang discovery bind addressable namespace/global C++ free operators with native owner operands. Exact function-pointer signatures retain scalar-left/right overloads, borrowed/mutable/value/rvalue argument modes, noexcept and automatic owner results without an additional wrapper move. Explicit native templates reuse structured arguments; std::bitset<64> free &, | and ^ targets support destination-type deduction and explicit constant specialization without custom headers. Full Go/C++ value, lifetime, move and eager logical-RHS traces, separate modules and C++/C ABI library clients provide evidence. Type/ordinary foreign-symbol validation remains unchanged; member-only operators and factories without native operands reject. Native infix/ADL lookup, hidden friends without addressable namespace declarations, enum-only operators, reference results, general conversions and arbitrary template discovery remain separate work."

func cppNativeFreeOperatorsEvidence() []backendEvidence {
	return []backendEvidence{
		{"internal/cppfrontendtest/native_free_operators_test.go", "TestCPPFrontendNativeFreeOperators"},
		{"internal/cppfrontendtest/native_free_operators_test.go", "TestCPPFrontendNativeFreeOperatorCLI"},
		{"internal/cppfrontendtest/native_free_operators_test.go", "TestCPPFrontendNativeFreeOperatorCompositions"},
		{"internal/cppfrontendtest/native_free_operators_reference_test.go", "TestCPPFrontendNativeFreeOperatorReference"},
		{"internal/cppfrontendtest/native_free_operators_stdlib_test.go", "TestCPPFrontendNativeFreeOperatorStandardLibrary"},
		{"internal/cppfrontendtest/native_free_operators_library_test.go", "TestCPPFrontendNativeFreeOperatorLibrary"},
		{"internal/cppfrontendtest/native_free_operators_validation_test.go", "TestCPPFrontendNativeFreeOperatorRejections"},
		{"internal/cppfrontendtest/native_free_operators_validation_test.go", "TestCPPFrontendNativeFreeOperatorSignatureGuards"},
	}
}
func connectCPPSourceNativeFreeOperators(rows []backendCapability) {
	for i := range rows {
		switch rows[i].ID {
		case "cpp-foreign-functions", "cpp-foreign-objects", "automatic-ownership", "borrowing-aliases", "returns", "generics":
		default:
			continue
		}
		rows[i].Scope += cppNativeFreeOperatorsScope
		rows[i].Evidence = append(rows[i].Evidence, cppNativeFreeOperatorsEvidence()...)
	}
}
