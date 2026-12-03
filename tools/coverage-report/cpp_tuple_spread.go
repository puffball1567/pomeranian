package main

func connectCPPTupleSpread(rows []backendCapability, source bool) {
	for i := range rows {
		switch rows[i].ID {
		case "multiple-results", "aggregates", "maps", "cpp-freestanding":
		default:
			continue
		}
		rows[i].Scope += " Contextually typed tuple literals concatenate copyable tuples and fixed arrays in source order, evaluating each segment once. Tuple rest bindings and assignments reindex the retained fields and support an empty tail. Empty tuple annotations and aliases use the zero-field structural record. Dynamic-arity spreads and copying move-only capabilities are rejected; tuple width remains at most 64."
		if source {
			rows[i].Implementation = append(rows[i].Implementation, "frontend/cpp/tuple_spread.cpp", "frontend/cpp/tuple_spread.hpp", "frontend/cpp/tuple_types.cpp", "frontend/cpp/arrays.cpp", "frontend/cpp/check.cpp")
		} else {
			rows[i].Implementation = append(rows[i].Implementation, "kir/tuple_concat.go")
			rows[i].Evidence = append(rows[i].Evidence, backendEvidence{"kir/tuple_concat_test.go", "TestTupleConcatContract"})
		}
		rows[i].Evidence = append(rows[i].Evidence,
			backendEvidence{"internal/cppfrontendtest/tuple_spread_test.go", "TestCPPFrontendTupleSpread"},
			backendEvidence{"internal/cppfrontendtest/tuple_spread_test.go", "TestCPPFrontendTupleSpreadEffects"},
			backendEvidence{"internal/cppfrontendtest/tuple_spread_test.go", "TestCPPFrontendTupleSpreadFreestanding"},
			backendEvidence{"internal/cppfrontendtest/tuple_spread_validation_test.go", "TestCPPFrontendTupleSpreadShapes"},
			backendEvidence{"internal/cppfrontendtest/tuple_spread_validation_test.go", "TestCPPFrontendTupleSpreadRejections"},
			backendEvidence{"internal/cppfrontendtest/tuple_spread_validation_test.go", "TestCPPFrontendTupleSpreadCompilerMemory"})
	}
}
