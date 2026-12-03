package main

const cppMixedConcatScope = " Concat accepts fixed/dynamic array operands in any order when at least one source operand is owning; all element types must match and have recursive copy proofs. The result is independently owned Array storage, preserves operand/element order and nested value boundaries, and snapshots every argument once before assembly. Empty fixed operands retain their element type, fixed-only source concat retains its fixed result, and hosted allocation policy remains required. General iterable conversion and heterogeneous elements are not implied."

func connectCPPMixedConcat(rows []backendCapability, source bool) {
	for i := range rows {
		switch rows[i].ID {
		case "arrays", "slices", "portable-generics", "aggregates":
		default:
			continue
		}
		rows[i].Scope += cppMixedConcatScope
		if source {
			rows[i].Implementation = append(rows[i].Implementation, "frontend/cpp/dynamic_concat.cpp", "frontend/cpp/dynamic_collections.cpp", "frontend/cpp/dynamic_arrays.cpp")
			rows[i].Evidence = append(rows[i].Evidence, backendEvidence{"internal/cppfrontendtest/mixed_concat_test.go", "TestCPPFrontendMixedConcat"})
			rows[i].Scope += " A 512-pair twelve-type handwritten-Go matrix observes eleven complete arrays, four nested arrays and three owning record values. Effect cases retain exact string bytes, once-only operand evaluation, ordered owner mutation/consume and discarded result cleanup."
		} else {
			rows[i].Implementation = append(rows[i].Implementation, "kir/dynamic_concat.go", "kir/dynamic_array_validate.go", "kir/dynamic_array_emit.go")
			rows[i].Evidence = append(rows[i].Evidence, backendEvidence{"kir/dynamic_concat_test.go", "TestMixedConcatValidation"}, backendEvidence{"kir/dynamic_concat_test.go", "TestMixedConcatTransport"})
		}
	}
}
