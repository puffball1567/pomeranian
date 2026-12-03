package main

func connectCPPSourceTupleWrites(rows []backendCapability) {
	for i := range rows {
		switch rows[i].ID {
		case "multiple-results", "aggregates", "named-types", "methods", "portable-generics", "cpp-freestanding":
		default:
			continue
		}
		rows[i].Scope += " Mutable positional tuples support constant-index assignment, arithmetic/bitwise/string compound updates, prefix/postfix increment/decrement and guarded boolean/callback assignment. Indexed paths compose through fixed arrays, source records/classes and destructuring targets. Tuple read/write selectors share one constant-position proof and normalize to existing checked value-set/value-update record paths; selector/RHS evaluation order and source-first destructuring snapshots remain unchanged. Copy snapshots and generic value bounds are retained; const roots, dynamic tuple positions, type mismatches and out-of-range positions are ordinary errors."
		rows[i].Implementation = append(rows[i].Implementation, "frontend/cpp/tuple_writes.cpp", "frontend/cpp/tuple_writes.hpp", "frontend/cpp/tuple_types.cpp", "frontend/cpp/check.cpp")
		rows[i].Evidence = append(rows[i].Evidence,
			backendEvidence{"internal/cppfrontendtest/tuple_writes_test.go", "TestCPPFrontendTupleWrites"},
			backendEvidence{"internal/cppfrontendtest/tuple_writes_test.go", "TestCPPFrontendTupleWritesEffects"},
			backendEvidence{"internal/cppfrontendtest/tuple_writes_test.go", "TestCPPFrontendTupleWritesFreestanding"},
			backendEvidence{"internal/cppfrontendtest/tuple_writes_validation_test.go", "TestCPPFrontendTupleWritesShapes"},
			backendEvidence{"internal/cppfrontendtest/tuple_writes_validation_test.go", "TestCPPFrontendTupleWritesRejections"},
			backendEvidence{"internal/cppfrontendtest/tuple_writes_validation_test.go", "TestCPPFrontendTupleWritesCompilerMemory"})
	}
}
