package main

const cppGenericIntegerTextScope = " Function-aware formatInteger/parseInteger validation accepts independently integer/signedInteger/unsignedInteger-constrained values/targets and radices. All eight fixed-width integer types retain their ranges and signedness; omitted radix is decimal and explicit bases retain the 2..36 precondition. Checked full-string parsing returns false/zero for invalid syntax or overflow; uppercase digits and one leading plus are supported, while unsigned minus rejects. Both operations stage value/owning-text before radix, including effectful symbolic operands and discarded results. No new opcode, runtime type dictionary, manual lifetime or ownership exemption is introduced."

func connectCPPGenericIntegerText(rows []backendCapability, source bool) {
	for i := range rows {
		switch rows[i].ID {
		case "portable-generics", "numeric-operations", "strings":
		default:
			continue
		}
		rows[i].Scope += cppGenericIntegerTextScope
		if source {
			rows[i].Scope += " A 2,240-group format matrix compares every byte of nine strings plus ten integer observations and nine flags per value type against handwritten Go, with all eight radix types, decimal defaults, concrete contextual callbacks and re-exports. A separate 3,036-group per-base parse matrix covers malformed signs, prefixes as digits, target bounds, upper/lowercase, arbitrary bytes and zero-on-failure. Sixteen effect rows check trace 123456, discarded conversions as 1234 and zero calls on unreached branches. Twenty compiler inputs cover acceptance/rejection. Generic record declarations, automatic base detection, invalid-base checked APIs and freestanding strings remain separate work."
			rows[i].Implementation = append(rows[i].Implementation, "frontend/cpp/strings.cpp")
			rows[i].Evidence = append(rows[i].Evidence, backendEvidence{"internal/cppfrontendtest/generic_integer_text_test.go", "TestCPPFrontendGenericIntegerText"})
		} else {
			rows[i].Implementation = append(rows[i].Implementation, "kir/string_integer.go", "kir/string_staging.go", "kir/validate_expression.go")
			rows[i].Evidence = append(rows[i].Evidence, backendEvidence{"kir/generic_integer_text_test.go", "TestGenericIntegerTextContextsAndTransport"})
		}
	}
}
