package kir

import (
	"strings"
	"testing"
)

func TestTextUTF8AccessContracts(t *testing.T) {
	text := Expression{Op: "string-literal", Type: TypeString, Value: "41"}
	position := Expression{Op: "constant", Type: TypeI64, Value: "0"}
	for _, tc := range []struct {
		op   string
		args []Expression
	}{
		{"string-utf8-at", []Expression{text, position}},
		{"string-utf8-slice", []Expression{text, position, position}},
		{"string-utf8-index-of", []Expression{text, text}},
		{"string-utf8-last-index-of", []Expression{text, text}},
		{"string-utf8-split", []Expression{text, text}},
		{"string-utf8-split-n", []Expression{text, text, position}},
		{"string-utf8-replace", []Expression{text, text, text}},
		{"string-utf8-replace-all", []Expression{text, text, text}},
	} {
		t.Run(tc.op, func(t *testing.T) {
			e := Expression{Op: tc.op, Type: textUTF8ResultType(tc.op), Arguments: tc.args}
			m := testRecordModule()
			m.Memory = MemoryHosted
			m.Functions = append(m.Functions, Function{
				Name: "Access", Symbol: "access", Result: e.Type, Body: []Statement{ownedReturn(e)},
			})
			data, _, err := Encode(m)
			if err != nil {
				t.Fatal(err)
			}
			decoded, err := Decode(data)
			if err != nil {
				t.Fatal(err)
			}
			if _, err = EmitCPP(decoded); err != nil {
				t.Fatal(err)
			}
			for i := range e.Arguments {
				bad := e
				bad.Arguments = append([]Expression(nil), e.Arguments...)
				bad.Arguments[i].Type = TypeU64
				if validateTextUTF8(bad) == nil {
					t.Fatal("invalid UTF-8 operand type accepted", i)
				}
			}
		})
	}
}

func TestTextUTF8AccessStaging(t *testing.T) {
	text := Expression{Op: "variable", Type: TypeString, Name: "value"}
	start := Expression{Op: "constant", Type: TypeI64, Value: "0"}
	end := Expression{Op: "call", Type: TypeI64, Target: "end"}
	e := Expression{
		Op: "string-utf8-slice", Type: textUTF8ResultType("string-utf8-slice"),
		Arguments: []Expression{text, start, end},
	}
	code := emitCPPTextUTF8(e, []string{"value", "0", "End()"})
	if !strings.Contains(code, "const auto kir_text_0 = value;") ||
		strings.Count(code, "End()") != 1 ||
		strings.Index(code, "kir_text_0 = value;") > strings.Index(code, "End()") ||
		needsCPPSequencing(e, map[string]bool{"end": true}) {
		t.Fatal(code)
	}
	e.Arguments[2] = start
	code = emitCPPTextUTF8(e, []string{"value", "0", "0"})
	if !strings.Contains(code, "const auto& kir_text_0 = value;") || !cppReadOnlyOperand(e) {
		t.Fatal(code)
	}
}
