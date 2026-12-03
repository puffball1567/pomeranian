package kir

import (
	"strings"
	"testing"
)

func TestTextUTF8SearchStaging(t *testing.T) {
	value := Expression{Op: "variable", Type: TypeString, Name: "value"}
	needle := Expression{Op: "call", Type: TypeString, Target: "needle"}
	e := Expression{
		Op: "string-utf8-last-index-of", Type: textUTF8ResultType("string-utf8-last-index-of"),
		Arguments: []Expression{value, needle},
	}
	code := emitCPPTextUTF8(e, []string{"value", "Needle()"})
	if !strings.Contains(code, "const auto kir_text_0 = value;") ||
		strings.Count(code, "Needle()") != 1 ||
		strings.Index(code, "kir_text_0 = value;") > strings.Index(code, "Needle()") ||
		!strings.Contains(code, ", true>(kir_text_0, kir_text_1)") ||
		needsCPPSequencing(e, map[string]bool{"needle": true}) {
		t.Fatal(code)
	}
	e.Arguments[1] = value
	code = emitCPPTextUTF8(e, []string{"value", "value"})
	if !strings.Contains(code, "const auto& kir_text_0 = value;") || !cppReadOnlyOperand(e) {
		t.Fatal(code)
	}
}
