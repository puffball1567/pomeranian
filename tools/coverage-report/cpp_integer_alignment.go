package main

const cppIntegerAlignmentScope = " Unsigned fixed-width values and unsignedInteger-constrained generics support tryBitCeil, tryAlignUp/tryAlignDown and isAligned. Alignment boundaries must be nonzero powers of two; checked failures return {ok:false,value:0}, and invalid predicate boundaries return false. Ceiling and upward-rounding bounds are checked before potentially overflowing arithmetic or bit operations. Inputs stage once with exact KIR types in source order; aliases, source function shadowing, result containers/callbacks, separate C++/C ABI wrappers and an audited nonallocating core compose. These integer-offset operations introduce no pointer provenance, actual storage alignment or bounded allocator guarantee. Signed/float/bool inputs, insufficient constraints, saved intrinsic references and explicit intrinsic type arguments remain rejected; scalar bitCeil keeps its existing representability precondition."

func connectCPPSourceIntegerAlignment(rows []backendCapability) {
	for i := range rows {
		switch rows[i].ID {
		case "numeric-operations", "portable-generics", "aggregates", "direct-functions", "closures-function-values", "cpp-freestanding", "c-abi-exports":
		default:
			continue
		}
		rows[i].Scope += cppIntegerAlignmentScope
		rows[i].Implementation = append(rows[i].Implementation, "frontend/cpp/integer_alignment.cpp", "frontend/cpp/check.cpp", "frontend/cpp/call_expressions.hpp")
		if rows[i].ID == "cpp-freestanding" {
			rows[i].Implementation = append(rows[i].Implementation, "internal/sourcecompiler/freestanding.go")
		}
		rows[i].Evidence = append(rows[i].Evidence, backendEvidence{"internal/cppfrontendtest/integer_alignment_test.go", "TestCPPFrontendIntegerAlignment"})
	}
}
