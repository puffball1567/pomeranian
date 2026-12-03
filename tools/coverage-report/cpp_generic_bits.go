package main

const cppGenericBitScope = " Unsigned-constrained bitWidth/bitFloor/bitCeil/hasSingleBit, rotateLeft/rotateRight and reverseBits/reverseBytes preserve the instantiated 8/16/32/64-bit width. Rotation counts may be concrete integers or independently integer/signedInteger/unsignedInteger-constrained parameters; modulo reduction precedes narrowing, including signed minima and uint64 maximum. Absent/insufficient constraints, mismatched results, unrelated metadata and builtin type arguments reject. No new opcode, floating profile, runtime type dictionary or ownership exemption is introduced."

func connectCPPGenericBits(rows []backendCapability, source bool) {
	for i := range rows {
		switch rows[i].ID {
		case "portable-generics", "numeric-operations", "cpp-native-intrinsics":
		default:
			continue
		}
		rows[i].Scope += cppGenericBitScope
		if source {
			rows[i].Scope += " A 6,406-group four-width matrix compares 27 complete bit values plus width/single-bit observations per width with handwritten Go, including all eight fixed-width rotation count types, same-width unsigned counts, defaults, contextual callbacks and re-exports. Effect traces check eight operand evaluations as 12345678, concrete rotation actuals as 12 and unreached branches as zero calls. Ceil inputs stay representable; generic records, arbitrary-width integers and unresolved sibling-effect trees remain separate work."
			rows[i].Implementation = append(rows[i].Implementation, "frontend/cpp/bit_operations.cpp")
			rows[i].Evidence = append(rows[i].Evidence, backendEvidence{"internal/cppfrontendtest/generic_bits_test.go", "TestCPPFrontendGenericBits"})
		} else {
			rows[i].Implementation = append(rows[i].Implementation, "kir/bit_shape.go", "kir/bit_transform.go", "kir/validate_expression.go")
			rows[i].Evidence = append(rows[i].Evidence, backendEvidence{"kir/generic_bits_test.go", "TestGenericBitContextsAndTransport"})
		}
	}
}
