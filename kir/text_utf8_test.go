package kir

import (
	"strings"
	"testing"
)

func TestTextUTF8PreludeScope(t *testing.T) {
	m := testRecordModule()
	code, err := EmitCPP(m)
	if err != nil || strings.Contains(string(code), "kir_utf8_") {
		t.Fatal("unused UTF-8 helper emitted", err)
	}
	m.Memory = MemoryHosted
	e := Expression{Op: "string-utf8-valid", Type: TypeBool, Arguments: []Expression{{Op: "string-literal", Type: TypeString, Value: "41"}}}
	m.Functions = append(m.Functions, Function{Name: "UTF8", Symbol: "utf8", Result: TypeBool, Body: []Statement{ownedReturn(e)}})
	code, err = EmitCPP(m)
	if err != nil || !strings.Contains(string(code), "kir_utf8_valid(kir_text_0)") {
		t.Fatal("UTF-8 helper missing", err)
	}
}

func TestTextUTF8Contracts(t *testing.T) {
	for _, op := range []string{"string-utf8-valid", "string-utf8-count", "string-utf8-decode", "string-utf8-encode"} {
		input := Expression{Op: "string-literal", Type: TypeString, Value: "41"}
		if op == "string-utf8-encode" {
			input = Expression{Op: "array-new", Type: ArrayType(0, TypeU32)}
		}
		e := Expression{Op: op, Type: textUTF8ResultType(op), Arguments: []Expression{input}}
		if err := validateTextUTF8(e); err != nil {
			t.Fatal(err)
		}
		m := testRecordModule()
		m.Memory = MemoryHosted
		m.Functions = append(m.Functions, Function{Name: "UTF8", Symbol: "utf8", Result: e.Type, Body: []Statement{ownedReturn(e)}})
		b, _, err := Encode(m)
		if err != nil {
			t.Fatal(err)
		}
		m, err = Decode(b)
		if err != nil {
			t.Fatal(err)
		}
		if _, err = EmitCPP(m); err != nil {
			t.Fatal(err)
		}
		for _, change := range []func(*Expression){func(e *Expression) { e.Name = "x" }, func(e *Expression) { e.Target = "x" }, func(e *Expression) { e.Value = "x" }, func(e *Expression) { e.Operator = "+" }, func(e *Expression) { e.Intrinsic = "x" }, func(e *Expression) { e.Fields = []string{"value"} }, func(e *Expression) { e.TypeArguments = []Type{TypeU32} }, func(e *Expression) { e.Type = TypeI64 }, func(e *Expression) { e.Arguments = nil }, func(e *Expression) { e.Arguments = []Expression{input, input} }, func(e *Expression) { e.Arguments = []Expression{{Op: "constant", Type: TypeI64, Value: "0"}} }} {
			bad := e
			change(&bad)
			if validateTextUTF8(bad) == nil {
				t.Fatal("invalid UTF-8 KIR accepted", op, bad)
			}
		}
		code := emitCPPTextUTF8(e, []string{"Build()"})
		if strings.Count(code, "Build()") != 1 || !strings.Contains(code, "const auto&") || needsCPPSequencing(e, map[string]bool{}) {
			t.Fatal(code)
		}
		e.Arguments[0] = Expression{Op: "variable", Type: input.Type, Name: "v"}
		if !cppReadOnlyOperand(e) {
			t.Fatal("UTF-8 operation misclassified as mutation")
		}
	}
}
