package main

const cppSequenceSnapshotScope = " Array and byte-string keys/values/entries methods return independent owning arrays; entries contain int64 index and typed value records in source order. Stored results, named/record-pattern loops, callback composition and nested/function/value-class payloads retain checked automatic copies. Nominal value classes use their field copy bounds; resource fields remain excluded. Indexed [index,value] loops type-check the original entries call, then elide builtin snapshots, preserving one-time receivers and nonallocating fixed-array loops. Visible extension calls are honored in ordinary/record loops; the optimized tuple form rejects extension or Map entries instead of silently bypassing dispatch. Byte values are uint8 without Unicode decoding. Invalid shapes/arity/types, unconstrained copies and saved/optional/explicit-type builtin calls remain rejected."

func connectCPPSourceSequenceSnapshots(rows []backendCapability) {
	for i := range rows {
		switch rows[i].ID {
		case "arrays", "slices", "strings", "methods", "aggregates", "range-loops", "portable-generics", "closures-function-values", "direct-functions", "cpp-freestanding":
		default:
			continue
		}
		rows[i].Scope += cppSequenceSnapshotScope
		rows[i].Implementation = append(rows[i].Implementation, "frontend/cpp/sequence_snapshots.cpp", "frontend/cpp/collection_methods.cpp", "frontend/cpp/check.cpp", "frontend/cpp/range_lower.cpp", "frontend/cpp/generic_copy_values.cpp", "frontend/cpp/dynamic_array_elements.cpp", "frontend/cpp/class_types.cpp", "frontend/cpp/call_expressions.hpp")
		rows[i].Evidence = append(rows[i].Evidence, backendEvidence{"internal/cppfrontendtest/sequence_snapshots_test.go", "TestCPPFrontendSequenceSnapshots"})
	}
}
