package main

func connectCPPSourceConcatStorage(rows []backendCapability) {
	for i := range rows {
		switch rows[i].ID {
		case "arrays", "slices", "portable-generics", "automatic-ownership":
		default:
			continue
		}
		rows[i].Scope += " Mixed concatenation and owning spreads borrow stable operands with read-only suffixes, move private temporaries and reserve from the checked combined length. A private first vector can supply the output buffer. This preserves independent results and operand evaluation order."
		rows[i].Evidence = append(rows[i].Evidence, backendEvidence{"internal/cppfrontendtest/concat_storage_test.go", "TestCPPFrontendConcatStorage"})
		rows[i].Scope += " The C++ emitter fuses nested concat operations over builtin scalar and string elements within the operand limit, including mixed fixed and owning segments. The expanded operand sequence uses the existing snapshot checks."
		rows[i].Evidence = append(rows[i].Evidence, backendEvidence{"internal/cppfrontendtest/concat_fusion_test.go", "TestCPPFrontendConcatFusion"})
		rows[i].Scope += " Fixed string concat transfers elements from staged temporaries and snapshots and copies elements from borrowed inputs."
		rows[i].Evidence = append(rows[i].Evidence, backendEvidence{"internal/cppfrontendtest/fixed_concat_move_test.go", "TestCPPFrontendFixedConcatMove"})
		rows[i].Scope += " Nested concat groups fixed string rows. Fixed and owning flat transfer string values and fixed string arrays from private storage in row order, preserving independent copies of borrowed rows."
		rows[i].Evidence = append(rows[i].Evidence, backendEvidence{"internal/cppfrontendtest/nested_string_move_test.go", "TestCPPFrontendNestedStringMove"})
	}
}
