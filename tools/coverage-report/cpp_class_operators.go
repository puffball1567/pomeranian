package main

const cppClassOperatorsScope = " Root source value classes define instance unary/binary operators with readonly receivers, fixed nonallocating operand/result value types and exact overload selection. Arithmetic, bitwise, shifts, comparison and logical-not forms lower to ordinary typed KIR calls. Declared equality overrides structural equality and supplies a checked C++20-style inequality rewrite when != is absent. Operand evaluation remains once and left-to-right; ordinary methods, constructors and explicitly allocating operator bodies compose. Native C++ reference operators, full Go value/flag comparisons and compiler/runtime memory checks provide executed evidence. Source-defined free operators, user conversions/ranking, source public operator ABI, allocating/resource-bearing signature types, generic/default/rest/static operators and compound/logical-and/or overloads remain separate work."

func cppClassOperatorsEvidence() []backendEvidence {
	return []backendEvidence{
		{"internal/cppfrontendtest/class_operators_test.go", "TestCPPFrontendClassOperators"},
		{"internal/cppfrontendtest/class_operators_test.go", "TestCPPFrontendClassOperatorCompositions"},
		{"internal/cppfrontendtest/class_operators_reference_test.go", "TestCPPFrontendClassOperatorNativeReference"},
		{"internal/cppfrontendtest/class_operators_effects_test.go", "TestCPPFrontendClassOperatorEffects"},
		{"internal/cppfrontendtest/class_operators_validation_test.go", "TestCPPFrontendClassOperatorRejections"},
		{"internal/cppfrontendtest/class_operators_validation_test.go", "TestCPPFrontendClassOperatorCompilerMemory"},
		{"internal/cppfrontendtest/class_operators_cli_test.go", "TestCPPFrontendClassOperatorCLI"},
	}
}
func connectCPPSourceClassOperators(rows []backendCapability) {
	for i := range rows {
		switch rows[i].ID {
		case "numeric-operations", "direct-functions", "records":
		default:
			continue
		}
		rows[i].Scope += cppClassOperatorsScope
		rows[i].Implementation = append(rows[i].Implementation, "frontend/cpp/class_operators.cpp", "frontend/cpp/class_operators.hpp")
		rows[i].Evidence = append(rows[i].Evidence, cppClassOperatorsEvidence()...)
	}
}
