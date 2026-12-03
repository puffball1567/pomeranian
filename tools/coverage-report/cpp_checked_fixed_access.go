package main

const cppCheckedFixedAccessScope = " Checked arrayRead/arrayWrite also accept bounded fixed arrays with recursively copyable value elements. Reads return {ok,value} with recursive defaults on misses; writes return {ok,value} with an independent fixed-array copy, unchanged on misses. All eight integer index widths and integer-constrained generic indices retain signed/unsigned range checks. Input, index and replacement evaluate once in order, including empty storage and failed writes; results may be discarded. Fixed integer/boolean access retains explicitly bounded freestanding storage without a vector or hosted allocator. Unproved generic/resource copies and noninteger indices reject; borrowed references, raw pointers and shared backing storage are not introduced."

func connectCPPCheckedFixedAccess(rows []backendCapability, source bool) {
	for i := range rows {
		switch rows[i].ID {
		case "arrays", "slices", "portable-generics", "aggregates":
		default:
			continue
		}
		rows[i].Scope += cppCheckedFixedAccessScope
		if source {
			rows[i].Implementation = append(rows[i].Implementation, "frontend/cpp/checked_array_access.cpp", "frontend/cpp/check.cpp")
			rows[i].Evidence = append(rows[i].Evidence, backendEvidence{"internal/cppfrontendtest/checked_fixed_test.go", "TestCPPFrontendCheckedFixedAccess"})
			rows[i].Scope += " A 512-pair twelve-type handwritten-Go matrix observes ten full fixed arrays, nine exact values, eighteen access flags, five complete owning records and four record flags across all eight index widths. Effects, contextual literals, zero extents, nullable callable defaults, freestanding boundaries and compiler-memory rejection paths are checked separately."
		} else {
			rows[i].Implementation = append(rows[i].Implementation, "kir/checked_array_access.go", "kir/array_emit.go", "kir/array_read_staging.go", "kir/ownership_effects.go")
			rows[i].Evidence = append(rows[i].Evidence, backendEvidence{"kir/checked_array_access_test.go", "TestCheckedFixedAccessContract"}, backendEvidence{"kir/checked_array_access_test.go", "TestCheckedFixedAccessGenericProofs"}, backendEvidence{"kir/checked_array_access_test.go", "TestCheckedFixedAccessTransport"})
		}
	}
}
