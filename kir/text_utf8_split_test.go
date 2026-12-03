package kir

import (
	"strings"
	"testing"
)

func TestTextUTF8SplitStaging(t *testing.T) {
	op := "string-utf8-split-n"
	e := Expression{Op: op, Type: textUTF8ResultType(op), Arguments: []Expression{
		{Op: "variable", Type: TypeString, Name: "input"},
		{Op: "variable", Type: TypeString, Name: "separator"},
		{Op: "call", Type: TypeI64, Target: "Limit"},
	}}
	code := emitCPPTextUTF8(e, []string{"input", "separator", "Limit()"})
	first := strings.Index(code, "const auto kir_text_0 = input;")
	second := strings.Index(code, "const auto kir_text_1 = separator;")
	third := strings.Index(code, "const auto kir_text_2 = Limit();")
	if first < 0 || second <= first || third <= second || strings.Count(code, "Limit()") != 1 ||
		needsCPPSequencing(e, map[string]bool{"Limit": true}) {
		t.Fatal(code)
	}
	e.Arguments[2] = Expression{Op: "constant", Type: TypeI64, Value: "2"}
	code = emitCPPTextUTF8(e, []string{"input", "separator", "2"})
	if !strings.Contains(code, "const auto& kir_text_0 = input;") ||
		!strings.Contains(code, "const auto& kir_text_1 = separator;") || !cppReadOnlyOperand(e) {
		t.Fatal(code)
	}
}
