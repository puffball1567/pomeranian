package main

const cppFixedFilterScope = " Fixed-array filter accepts bounded copyable input values and returns an independently owned Array of the input element type. Input and callback captures remain snapshots, predicates run once per element in ascending index order, and no-match output grows no buffer. Structural non-null callback proofs or explicit fallbacks are required even for empty inputs; unproved generic/resource storage and freestanding owning output reject. Fixed scalar, string, nested array, copy-record and nullable function-value elements share the owning selection emitter without an intermediate dynamic input or a new opcode."

func connectCPPFixedFilter(rows []backendCapability, source bool) {
	for i := range rows {
		switch rows[i].ID {
		case "arrays", "slices", "portable-generics", "closures-function-values":
		default:
			continue
		}
		rows[i].Scope += cppFixedFilterScope
		if source {
			rows[i].Implementation = append(rows[i].Implementation, "frontend/cpp/array_algorithms.cpp", "frontend/cpp/dynamic_algorithms.cpp")
			rows[i].Scope += " A 512-pair twelve-type handwritten-Go matrix compares ten complete arrays, preserving exact floating bits and string bytes. Additional complete owning-record/function-value results, callback defaults, 128 effect rows and accepted/rejected compiler-memory cases cover composition and lifetime. Named and anonymous generic predicates retain enclosing copy bounds and lexical type arguments; mutable or escaping captures remain unsupported."
			rows[i].Evidence = append(rows[i].Evidence, backendEvidence{"internal/cppfrontendtest/fixed_filter_test.go", "TestCPPFrontendFixedFilter"})
		} else {
			rows[i].Implementation = append(rows[i].Implementation, "kir/array_filter.go", "kir/array_algorithms.go", "kir/dynamic_algorithms.go", "kir/dynamic_selection_emit.go")
			rows[i].Evidence = append(rows[i].Evidence, backendEvidence{"kir/array_filter_test.go", "TestFixedArrayFilterContract"}, backendEvidence{"kir/array_filter_test.go", "TestFixedArrayFilterCopyBounds"}, backendEvidence{"kir/array_filter_test.go", "TestFixedArrayFilterTransport"})
		}
	}
}
