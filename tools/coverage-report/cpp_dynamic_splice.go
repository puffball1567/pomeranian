package main

const cppDynamicSpliceScope = " Dynamic toSpliced returns an independent Array<T> after deletion, insertion or replacement, with required int64 start/delete count and 0..64 exactly typed inserted values. Negative starts count backward and clip; negative delete counts remove zero and oversized counts clip to the available suffix, including int64 extrema without signed overflow. All twelve scalar/string families and private generic wrappers compose; raw floating bits and NUL/UTF-8 strings survive copying. Operands finish once left-to-right with staged owner effects and automatic cleanup; contextually typed literals, value arrows, modules and private vector use behind scalar C++/C APIs are verified. Fixed-array splice retains its compile-time extent contract. Public vector ABI, general resource elements, bounded/recoverable allocation and in-place mutation remain pending."

func connectCPPDynamicSplice(rows []backendCapability, source bool) {
	for i := range rows {
		if rows[i].ID != "slices" {
			continue
		}
		rows[i].Scope += cppDynamicSpliceScope
		if source {
			rows[i].Implementation = append(rows[i].Implementation, "frontend/cpp/dynamic_splice.cpp", "frontend/cpp/check.cpp", "frontend/cpp/dynamic_collections.cpp")
		} else {
			rows[i].Implementation = append(rows[i].Implementation, "kir/dynamic_splice.go", "kir/dynamic_collections.go", "kir/dynamic_array_emit.go")
			rows[i].Evidence = append(rows[i].Evidence, backendEvidence{"kir/dynamic_splice_test.go", "TestDynamicSpliceValidationAndEmission"}, backendEvidence{"kir/dynamic_splice_test.go", "TestDynamicSpliceRejections"}, backendEvidence{"kir/dynamic_splice_ownership_test.go", "TestDynamicSpliceOwnershipSequencing"})
		}
		rows[i].Evidence = append(rows[i].Evidence, backendEvidence{"internal/cppfrontendtest/dynamic_splice_test.go", "TestCPPFrontendDynamicSplice"})
	}
}
