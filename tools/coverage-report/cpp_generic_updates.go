package main

const cppGenericUpdateScope = " Function-aware validation admits constrained numeric compound updates through fixed arrays and mixed local record/array paths. Number/floating constraints support four arithmetic updates; integer/signedInteger/unsignedInteger also support remainder, bitwise and integer-count shifts. Checked add/sub/mul return local wrapped values and overflow flags for integer-constrained operands; saturating add/sub/mul select the signed/unsigned bound at C++ instantiation. Context-free or unconstrained operators retain rejection, as do invalid constraints, const roots, paths, RHS types and negative constant shifts. Selectors and RHS retain once-only ordered evaluation and independent value copies. No opcode, manual lifetime rule or ownership exemption is added."

func connectCPPGenericUpdates(rows []backendCapability, source bool) {
	for i := range rows {
		switch rows[i].ID {
		case "arrays", "numeric-operations", "portable-generics":
		default:
			continue
		}
		rows[i].Scope += cppGenericUpdateScope
		if source {
			rows[i].Scope += " A 1,280-pair ten-type source-import matrix compares 41 values and six flags per integer type and 26 values per float width with handwritten Go; arbitrary-precision arithmetic independently checks overflow and saturation. Native traces verify generic indexed/mixed selectors and RHS as 123 once, checked/saturating call actuals as 12 once, and zero calls on unreached branches. Generic record declarations, dynamic-container compound updates and resource-bearing payloads remain outside this extension."
			rows[i].Implementation = append(rows[i].Implementation, "frontend/cpp/scalar_types.cpp", "frontend/cpp/arrays.cpp", "frontend/cpp/value_writes.cpp", "frontend/cpp/checked_arithmetic.cpp")
			rows[i].Evidence = append(rows[i].Evidence, backendEvidence{"internal/cppfrontendtest/generic_updates_test.go", "TestCPPFrontendGenericUpdates"})
		} else {
			rows[i].Implementation = append(rows[i].Implementation, "kir/array_validate.go", "kir/value_path_validate.go", "kir/checked_arithmetic.go", "kir/saturating_arithmetic.go", "kir/validate_expression.go")
			rows[i].Evidence = append(rows[i].Evidence, backendEvidence{"kir/generic_updates_test.go", "TestGenericUpdateAndOverflowContexts"})
		}
	}
}
