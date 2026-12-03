package kir

import (
	"strings"
	"testing"
)

func TestTextUTF8ReplaceStaging(t *testing.T) {
	for _, op := range []string{"string-utf8-replace", "string-utf8-replace-all"} {
		e := Expression{Op: op, Type: textUTF8ResultType(op), Arguments: []Expression{
			{Op: "variable", Type: TypeString, Name: "input"},
			{Op: "variable", Type: TypeString, Name: "needle"},
			{Op: "call", Type: TypeString, Target: "Replacement"},
		}}
		code := emitCPPTextUTF8(e, []string{"input", "needle", "Replacement()"})
		first := strings.Index(code, "const auto kir_text_0 = input;")
		second := strings.Index(code, "const auto kir_text_1 = needle;")
		third := strings.Index(code, "const auto& kir_text_2 = Replacement();")
		if first < 0 || second <= first || third <= second || strings.Count(code, "Replacement()") != 1 ||
			needsCPPSequencing(e, map[string]bool{"Replacement": true}) {
			t.Fatal(code)
		}
		e.Arguments[2] = Expression{Op: "variable", Type: TypeString, Name: "replacement"}
		code = emitCPPTextUTF8(e, []string{"input", "needle", "replacement"})
		if !strings.Contains(code, "const auto& kir_text_0 = input;") ||
			!strings.Contains(code, "const auto& kir_text_1 = needle;") || !cppReadOnlyOperand(e) {
			t.Fatal(code)
		}
	}
}
