package kir

import (
	"strings"
	"testing"
)

func TestTextHexContracts(t *testing.T) {
	text := Expression{Op: "string-literal", Type: TypeString, Value: "3030"}
	for _, op := range []string{"string-hex-encode", "string-hex-decode"} {
		e := Expression{Op: op, Type: checkedByteStringResultType(), Arguments: []Expression{text}}
		if err := validateTextHex(e); err != nil {
			t.Fatal(err)
		}
		m := testRecordModule()
		m.Memory = MemoryHosted
		m.Functions[0].Body = []Statement{ownedReturn(Expression{Op: "constant", Type: TypeI64, Value: "42"})}
		m.Functions = append(m.Functions, Function{Name: "Hex", Symbol: "hex", Result: e.Type, Body: []Statement{ownedReturn(e)}})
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
		for _, change := range []func(*Expression){
			func(e *Expression) { e.Name = "extra" }, func(e *Expression) { e.Target = "extra" },
			func(e *Expression) { e.Operator = "+" }, func(e *Expression) { e.Intrinsic = "extra" },
			func(e *Expression) { e.Value = "extra" }, func(e *Expression) { e.Fields = []string{"ok"} },
			func(e *Expression) { e.TypeArguments = []Type{TypeString} }, func(e *Expression) { e.Type = TypeString },
			func(e *Expression) { e.Arguments = nil }, func(e *Expression) { e.Arguments = []Expression{text, text} },
			func(e *Expression) { e.Arguments = []Expression{{Op: "constant", Type: TypeI64, Value: "0"}} },
			func(e *Expression) { e.Type = RecordType([]RecordField{{"ok", TypeI64}, {"value", TypeString}}) },
			func(e *Expression) {
				e.Type = RecordType([]RecordField{{"ok", TypeBool}, {"value", TypeString}, {"extra", TypeBool}})
			},
		} {
			bad := e
			change(&bad)
			if validateTextHex(bad) == nil {
				t.Fatal("malformed hex conversion accepted", bad)
			}
		}
	}
}

func TestTextHexStagingAndPrelude(t *testing.T) {
	for _, op := range []string{"string-hex-encode", "string-hex-decode"} {
		e := Expression{Op: op, Type: checkedByteStringResultType(), Arguments: []Expression{{Op: "call", Type: TypeString}}}
		code := emitCPPTextHex(e, []string{"Build()"})
		if strings.Count(code, "Build()") != 1 || needsCPPSequencing(e, map[string]bool{}) {
			t.Fatal(code)
		}
		e.Arguments[0].Op = "variable"
		if !cppReadOnlyOperand(e) {
			t.Fatal("read-only conversion classified as mutation")
		}
	}
	m := testRecordModule()
	code, err := EmitCPP(m)
	if err != nil || strings.Contains(string(code), "kir_text_hex") {
		t.Fatal("unused helper emitted", err)
	}
	m.Memory = MemoryHosted
	e := Expression{Op: "string-hex-encode", Type: checkedByteStringResultType(), Arguments: []Expression{{Op: "string-literal", Type: TypeString, Value: "ff"}}}
	m.Functions = append(m.Functions, Function{Name: "Hex", Symbol: "hex", Result: e.Type, Body: []Statement{ownedReturn(e)}})
	code, err = EmitCPP(m)
	if err != nil || !strings.Contains(string(code), "kir_text_hex<") {
		t.Fatal("missing hex helper", err)
	}
}
