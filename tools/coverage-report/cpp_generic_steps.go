package main

const cppGenericStepScope = " Numeric prefix/postfix increment/decrement statements lower their synthetic unit to an ordinary checked conversion after destination typing. Integer/signedInteger/unsignedInteger/number/floating constraints support mutable local values, fixed/nested arrays and mixed record/index paths, including for updates. Existing wrapping and operation-level float rounding are retained; selectors execute once, copies stay independent, continue executes the for update and break omits it. The private parser marker does not reach KIR/C++; no opcode, runtime numeric dispatch, manual lifetime or ownership exemption is added."

func connectCPPGenericSteps(rows []backendCapability, source bool) {
	for i := range rows {
		switch rows[i].ID {
		case "portable-generics", "numeric-operations", "arrays", "aggregates", "for-loops":
		default:
			continue
		}
		rows[i].Scope += cppGenericStepScope
		if source {
			rows[i].Scope += " A 2,276-group ten-type matrix compares 39 complete observations per integer and 35 per float width with handwritten Go, including defaults, concrete callbacks and imports/re-exports. Sixteen native effect rows check indexed selectors as 12, mixed paths as 1234 and for updates as 1112; unreached branches make zero calls. Twenty compiler inputs exercise acceptance/rejection. Expression-valued increments, generic record declarations, dynamic-container indexed steps and implicit arbitrary literal coercion remain separate work."
			rows[i].Implementation = append(rows[i].Implementation, "frontend/cpp/parser.cpp", "frontend/cpp/check.cpp", "frontend/cpp/numeric_conversion.cpp")
			rows[i].Evidence = append(rows[i].Evidence, backendEvidence{"internal/cppfrontendtest/generic_steps_test.go", "TestCPPFrontendGenericSteps"})
		} else {
			rows[i].Implementation = append(rows[i].Implementation, "kir/numeric_conversion.go", "kir/array_validate.go", "kir/generic_loops.go")
			rows[i].Evidence = append(rows[i].Evidence, backendEvidence{"kir/generic_steps_test.go", "TestGenericStepLoweringAndTransport"})
		}
	}
}
