package main

func connectCPPSourceIntegerOperationConstants(rows []backendCapability) {
	for i := range rows {
		switch rows[i].ID {
		case "numeric-operations", "aggregates", "arrays", "cpp-freestanding":
		default:
			continue
		}
		rows[i].Scope += " Module constants and pure fixed-array bounds fold tryDiv/tryRem/tryNeg/tryAbs, saturatingNeg/saturatingAbs, midpoint and tryGcd/tryLcm across all eight fixed-width integer types. Checked flags, zero-on-failure, saturation, rounding toward the first midpoint endpoint and unsigned magnitudes are preserved. Forward dependencies, record projections, lazy expressions and bounded freestanding tables work with the folded values."
		rows[i].Implementation = append(rows[i].Implementation, "frontend/cpp/constant_integer_operations.cpp")
		rows[i].Evidence = append(rows[i].Evidence,
			backendEvidence{"internal/cppfrontendtest/integer_operation_constants_test.go", "TestCPPFrontendIntegerOperationConstants"},
			backendEvidence{"internal/cppfrontendtest/integer_operation_constant_shapes_test.go", "TestCPPFrontendIntegerOperationConstantExtent"},
			backendEvidence{"internal/cppfrontendtest/integer_operation_constant_shapes_test.go", "TestCPPFrontendIntegerOperationConstantRejections"})
	}
}
