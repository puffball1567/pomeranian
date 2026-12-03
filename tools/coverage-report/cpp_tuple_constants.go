package main

func connectCPPSourceTupleConstants(rows []backendCapability) {
	for i := range rows {
		switch rows[i].ID {
		case "multiple-results", "aggregates", "named-types", "methods", "cpp-freestanding":
		default:
			continue
		}
		rows[i].Scope += " Module tuple constants fold length, fixed-array conversion, spread/concat, slicing, reversal and replacement through canonical record/array values, retaining the shared node/string copy budgets. Tuple read/write selectors and transform bounds accept checked pure constant expressions, with width-preserving integer arithmetic and lazy constant evaluation after every branch passes the purity check. Tuple-derived values compose with fixed-array extents and local aliases. Runtime names/calls, declared extension evaluation and unsupported complex/capability constants remain rejected; this does not execute arbitrary constexpr functions or propagate runtime locals."
		rows[i].Implementation = append(rows[i].Implementation, "frontend/cpp/constant_tuples.cpp", "frontend/cpp/constant_tuples.hpp", "frontend/cpp/constant_aggregates.cpp", "frontend/cpp/constant_evaluation.cpp", "frontend/cpp/constant_bounds.cpp", "frontend/cpp/tuple_types.cpp", "frontend/cpp/tuple_transform_bounds.cpp", "frontend/cpp/module_constants.cpp", "frontend/cpp/constant_extents.cpp")
		rows[i].Evidence = append(rows[i].Evidence,
			backendEvidence{"internal/cppfrontendtest/tuple_constants_test.go", "TestCPPFrontendTupleConstants"},
			backendEvidence{"internal/cppfrontendtest/tuple_constants_test.go", "TestCPPFrontendTupleConstantBounds"},
			backendEvidence{"internal/cppfrontendtest/tuple_constants_test.go", "TestCPPFrontendTupleConstantsFreestanding"},
			backendEvidence{"internal/cppfrontendtest/tuple_constants_validation_test.go", "TestCPPFrontendTupleConstantShapes"},
			backendEvidence{"internal/cppfrontendtest/tuple_constants_validation_test.go", "TestCPPFrontendTupleConstantRejections"},
			backendEvidence{"internal/cppfrontendtest/tuple_constants_validation_test.go", "TestCPPFrontendTupleConstantBudgets"},
			backendEvidence{"internal/cppfrontendtest/tuple_constants_validation_test.go", "TestCPPFrontendTupleConstantsCompilerMemory"})
	}
}
