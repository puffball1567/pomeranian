package kir

import (
	"bytes"
	"testing"
)

func scalarSwitchModule() Module {
	x := ownedVar("x", TypeU32)
	f := Function{Name: "Choose", Symbol: "choose", Parameters: []Value{{Name: "x", Type: TypeU32}}, Result: TypeU32,
		Body: []Statement{{Op: "switch", Value: &x, Cases: []SwitchCase{
			{Values: []Expression{effectConstant(1)}, Fallthrough: true},
			{Default: true, Body: []Statement{ownedReturn(effectConstant(42))}},
		}}}}
	return Module{Version: Version, Name: "switch", Entry: "kir_result", Functions: []Function{
		f, {Name: "Result", Symbol: "kir_result", ExportC: true, Result: TypeU32, Body: []Statement{ownedReturn(ownedCall("choose", TypeU32, effectConstant(1)))}}}}
}

func TestSwitchRoundtripAndTargets(t *testing.T) {
	m := scalarSwitchModule()
	encoded, summary, err := Encode(m)
	if err != nil {
		t.Fatal(err)
	}
	decoded, err := Decode(encoded)
	if err != nil {
		t.Fatal(err)
	}
	again, other, err := Encode(decoded)
	if err != nil || !bytes.Equal(encoded, again) || summary != other || summary.StatementCount != 3 {
		t.Fatal("switch roundtrip or nested statement count changed")
	}
	goCode, err := EmitGo(m, "generated")
	if err != nil {
		t.Fatal(err)
	}
	cpp, err := EmitCPP(m)
	if err != nil {
		t.Fatal(err)
	}
	runGeneratedGo(t, goCode, "42")
	runGeneratedCPP(t, cpp, "42")
}

func TestSwitchValidationBoundaries(t *testing.T) {
	for _, tc := range []struct {
		name string
		edit func(*Statement)
	}{
		{"missing subject", func(s *Statement) { s.Value = nil }},
		{"untyped subject", func(s *Statement) { v := effectConstant(0); v.Type = TypeConstInt; s.Value = &v }},
		{"unrelated body", func(s *Statement) { s.Body = []Statement{{Op: "return"}} }},
		{"empty case", func(s *Statement) { s.Cases[0].Values = nil }},
		{"duplicate default", func(s *Statement) { s.Cases[0] = SwitchCase{Default: true} }},
		{"default with values", func(s *Statement) { s.Cases[0].Default = true }},
		{"duplicate constant", func(s *Statement) {
			s.Cases[0].Values = append(s.Cases[0].Values, Expression{Op: "constant", Type: TypeConstInt, Value: "0x1"})
		}},
		{"mismatched type", func(s *Statement) { s.Cases[0].Values = []Expression{effectBool(true)} }},
		{"constant overflow", func(s *Statement) {
			s.Cases[0].Values = []Expression{{Op: "constant", Type: TypeConstInt, Value: "4294967296"}}
		}},
		{"last fallthrough", func(s *Statement) { s.Cases[1] = SwitchCase{Default: true, Fallthrough: true} }},
		{"stopped fallthrough", func(s *Statement) { s.Cases[0].Body = []Statement{{Op: "break"}} }},
		{"continue outside loop", func(s *Statement) { s.Cases[1].Body = []Statement{{Op: "continue"}} }},
		{"break is not return", func(s *Statement) { s.Cases[1].Body = []Statement{{Op: "break"}} }},
		{"missing default return", func(s *Statement) { s.Cases = s.Cases[:1]; s.Cases[0].Fallthrough = false }},
		{"after break", func(s *Statement) { s.Cases[1].Body = []Statement{{Op: "break"}, ownedReturn(effectConstant(2))} }},
	} {
		t.Run(tc.name, func(t *testing.T) {
			m := scalarSwitchModule()
			tc.edit(&m.Functions[0].Body[0])
			if err := Validate(m); err == nil {
				t.Fatal("invalid switch accepted")
			}
			if _, _, err := Encode(m); err == nil {
				t.Fatal("invalid switch encoded")
			}
			if _, err := EmitGo(m, "main"); err == nil {
				t.Fatal("invalid switch emitted to Go")
			}
			if _, err := EmitCPP(m); err == nil {
				t.Fatal("invalid switch emitted to C++")
			}
		})
	}
}

func TestSwitchOwnershipAndTraversal(t *testing.T) {
	m := scalarSwitchModule()
	m.Memory = MemoryHosted
	owner := ownedNew(effectConstant(3))
	s := &m.Functions[0].Body[0]
	s.Cases[0].Body = []Statement{ownedDeclare("owner", owner)}
	if err := Validate(m); err != nil {
		t.Fatal("case-local owner rejected", err)
	}
	s.Cases[0].Body = nil
	s.Cases[0].Values = []Expression{ownedRead(owner)}
	if err := Validate(m); err != nil {
		t.Fatal("temporary label observation rejected", err)
	}
	m.Memory = ""
	if err := validateMemoryPolicy(m); err == nil {
		t.Fatal("memory traversal missed switch values")
	}
}
