package main

func connectCPPTupleSequences(rows []backendCapability, source bool) {
	for i := range rows {
		switch rows[i].ID {
		case "multiple-results", "aggregates", "range-loops", "slices", "methods", "portable-generics", "cpp-freestanding":
		default:
			continue
		}
		rows[i].Scope += " Positional tuples expose len(tuple) and read-only .length while evaluating their operand once, including heterogeneous and empty tuples. Copyable uniform tuples convert with .toArray() to independent fixed arrays, and empty tuples require .toArray<T>(). Direct for-of snapshots uniform tuple values. Converted arrays compose with checked runtime indexing, relative .at(), array snapshots and existing algorithms. Declared extensions keep method precedence. Heterogeneous array conversion and unproved capability/generic copies are rejected."
		if source {
			rows[i].Implementation = append(rows[i].Implementation, "frontend/cpp/tuple_sequences.cpp", "frontend/cpp/tuple_sequences.hpp", "frontend/cpp/collection_methods.cpp", "frontend/cpp/collection_access.cpp", "frontend/cpp/range_snapshots.cpp", "frontend/cpp/check.cpp")
		} else {
			rows[i].Implementation = append(rows[i].Implementation, "kir/tuple_sequences.go")
			rows[i].Evidence = append(rows[i].Evidence, backendEvidence{"kir/tuple_sequences_test.go", "TestTupleSequenceContracts"})
		}
		rows[i].Evidence = append(rows[i].Evidence,
			backendEvidence{"internal/cppfrontendtest/tuple_sequences_test.go", "TestCPPFrontendTupleSequences"},
			backendEvidence{"internal/cppfrontendtest/tuple_sequences_test.go", "TestCPPFrontendTupleSequencesEffects"},
			backendEvidence{"internal/cppfrontendtest/tuple_sequences_test.go", "TestCPPFrontendTupleSequencesFreestanding"},
			backendEvidence{"internal/cppfrontendtest/tuple_sequences_validation_test.go", "TestCPPFrontendTupleSequencesShapes"},
			backendEvidence{"internal/cppfrontendtest/tuple_sequences_validation_test.go", "TestCPPFrontendTupleSequencesRejections"},
			backendEvidence{"internal/cppfrontendtest/tuple_sequences_validation_test.go", "TestCPPFrontendTupleSequencesCompilerMemory"})
	}
}
