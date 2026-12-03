package kir

import (
	"bytes"
	"testing"
)

func nestedArrayWriteModule() Module {
	m := scalarArrayModule()
	typ := ArrayType(2, ArrayType(3, TypeU32))
	m.Functions[0].Body[0].Type = typ
	s := &m.Functions[0].Body[1]
	s.Type = typ
	s.Index = nil
	s.Indices = []Expression{effectConstant(1), effectConstant(2)}
	m.Functions[0].Body[2] = ownedReturn(nestedArrayRead(ownedVar("a", typ), s.Indices...))
	return m
}
func TestNestedArrayWriteRoundtrip(t *testing.T) {
	m := nestedArrayWriteModule()
	encoded, summary, err := Encode(m)
	if err != nil {
		t.Fatal(err)
	}
	decoded, err := Decode(encoded)
	if err != nil {
		t.Fatal(err)
	}
	again, other, err := Encode(decoded)
	if err != nil || !bytes.Equal(encoded, again) || summary != other {
		t.Fatal("nested write roundtrip changed")
	}
	goCode, err := EmitGo(decoded, "generated")
	if err != nil {
		t.Fatal(err)
	}
	cpp, err := EmitCPP(decoded)
	if err != nil {
		t.Fatal(err)
	}
	runGeneratedGo(t, goCode, "42")
	runGeneratedCPP(t, cpp, "42")
}
func TestNestedArrayWriteValidation(t *testing.T) {
	for _, tc := range []struct {
		name string
		edit func(*Module)
	}{
		{"both paths", func(m *Module) { i := effectConstant(1); m.Functions[0].Body[1].Index = &i }},
		{"one multilevel index", func(m *Module) { m.Functions[0].Body[1].Indices = m.Functions[0].Body[1].Indices[:1] }},
		{"too many indices", func(m *Module) { s := &m.Functions[0].Body[1]; s.Indices = append(s.Indices, effectConstant(0)) }},
		{"outer bound", func(m *Module) { m.Functions[0].Body[1].Indices[0] = effectConstant(2) }},
		{"inner bound", func(m *Module) { m.Functions[0].Body[1].Indices[1] = effectConstant(3) }},
		{"negative inner", func(m *Module) {
			m.Functions[0].Body[1].Indices[1] = Expression{Op: "constant", Type: TypeI64, Value: "-1"}
		}},
		{"noninteger inner", func(m *Module) { m.Functions[0].Body[1].Indices[1] = effectBool(true) }},
		{"unknown inner", func(m *Module) { m.Functions[0].Body[1].Indices[1] = ownedVar("missing", TypeU32) }},
		{"wrong leaf", func(m *Module) { v := effectBool(true); m.Functions[0].Body[1].Value = &v }},
		{"unrelated path", func(m *Module) { m.Functions[0].Body[0].Indices = []Expression{effectConstant(0), effectConstant(0)} }},
		{"row update", func(m *Module) {
			s := &m.Functions[0].Body[1]
			s.Op = "array-update"
			s.Operator = "+"
			i := s.Indices[0]
			s.Index = &i
			s.Indices = nil
		}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			m := nestedArrayWriteModule()
			tc.edit(&m)
			if err := Validate(m); err == nil {
				t.Fatal("invalid nested write accepted")
			}
			if _, _, err := Encode(m); err == nil {
				t.Fatal("invalid nested write encoded")
			}
			if _, err := EmitGo(m, "main"); err == nil {
				t.Fatal("invalid nested write emitted to Go")
			}
			if _, err := EmitCPP(m); err == nil {
				t.Fatal("invalid nested write emitted to C++")
			}
		})
	}
}
