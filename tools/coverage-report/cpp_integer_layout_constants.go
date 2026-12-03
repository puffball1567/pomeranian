package main

func connectCPPSourceIntegerLayoutConstants(rows []backendCapability) {
	for i := range rows {
		switch rows[i].ID {
		case "numeric-operations", "floating-point", "aggregates", "arrays", "cpp-freestanding":
		default:
			continue
		}
		rows[i].Scope += " Module constants and pure array bounds fold checked bit ceiling, unsigned integer alignment, checked integer/floating conversion to fixed-width integers and saturating conversion from integers. Alignment preserves power-of-two and overflow checks. Float-to-integer folding truncates before checking exact power-of-two bounds and rejects NaN and infinity. A checked result can determine a freestanding fixed array's length before KIR emission."
		rows[i].Implementation = append(rows[i].Implementation, "frontend/cpp/constant_integer_alignment.cpp", "frontend/cpp/constant_integer_conversion.cpp")
		rows[i].Evidence = append(rows[i].Evidence,
			backendEvidence{"internal/cppfrontendtest/integer_layout_constants_test.go", "TestCPPFrontendIntegerLayoutConstants"},
			backendEvidence{"internal/cppfrontendtest/integer_layout_constant_shapes_test.go", "TestCPPFrontendIntegerLayoutConstantExtent"},
			backendEvidence{"internal/cppfrontendtest/integer_layout_constant_shapes_test.go", "TestCPPFrontendIntegerLayoutConstantRejections"})
	}
}
