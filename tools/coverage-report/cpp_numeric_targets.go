package main

const cppNumericTargetScope = " Symbolic numeric cast targets are universally checked: floating targets accept numeric sources; number targets accept integer sources or an identity from the same parameter. Different number parameters and floating-to-potential-integer casts reject, including unused declarations. Target-dependent C++ if-constexpr dispatch reuses existing wrapping and IEEE conversion helpers without runtime type tags or ownership exemptions; integer-only targets do not require the optional floating definition. Typed F(1)/N(1) units compose with expressions, discards, value defaults, type defaults and concrete contextual callbacks."

func connectCPPNumericTargets(rows []backendCapability, source bool) {
	for i := range rows {
		switch rows[i].ID {
		case "portable-generics", "numeric-operations", "floating-point":
		default:
			continue
		}
		rows[i].Scope += cppNumericTargetScope
		if source {
			rows[i].Scope += " A 2,276-group source-import matrix compares twenty floating-target and eighty number-target pairs, ten identity/unit pairs and six floating default/unit/callback results with handwritten Go. Native traces check symbolic casts, identity, discarded conversions and typed-default calls as 12345 once, with zero calls on unreached branches. NaN outputs compare by classification; all other bits match. Twenty-one accepted/rejected compiler inputs receive memory checks. Generic record declarations, implicit literal coercion and unresolved generic sibling-effect trees remain separate work."
			rows[i].Implementation = append(rows[i].Implementation, "frontend/cpp/numeric_conversion.cpp")
			rows[i].Evidence = append(rows[i].Evidence, backendEvidence{"internal/cppfrontendtest/numeric_targets_test.go", "TestCPPFrontendNumericTargets"})
		} else {
			rows[i].Implementation = append(rows[i].Implementation, "kir/numeric_conversion.go", "kir/runtime_scalar_cpp.go", "kir/emit_cpp_expression.go")
			rows[i].Evidence = append(rows[i].Evidence, backendEvidence{"kir/numeric_targets_test.go", "TestSymbolicNumericTargetContextsAndTransport"})
		}
	}
}
