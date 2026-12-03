package kir

import (
	"bytes"
	"testing"
)

func testRecordModule() Module {
	typ := RecordType([]RecordField{{"value", TypeI64}, {"flag", TypeBool}})
	v := ownedVar("props", typ)
	field := Expression{Op: "record-field", Type: TypeI64, Name: "value", Arguments: []Expression{v}}
	value := Expression{Op: "constant", Type: TypeI64, Value: "42"}
	return Module{Version: Version, Name: "records", Entry: "result", Functions: []Function{{
		Name: "result", Symbol: "result", Result: TypeI64, ExportC: true,
		Body: []Statement{{Op: "declare", Name: "props", Type: typ}, {Op: "record-set", Type: typ, Name: "props", Fields: []string{"value"}, Value: &value}, ownedReturn(field)},
	}}}
}

func TestRecordValueExecution(t *testing.T) {
	m := testRecordModule()
	before, _, err := Encode(m)
	if err != nil {
		t.Fatal(err)
	}
	decoded, err := Decode(before)
	if err != nil {
		t.Fatal(err)
	}
	for _, backend := range []Backend{BackendGo, BackendCPP} {
		code, err := EmitExecutable(decoded, backend)
		if err != nil {
			t.Fatal(err)
		}
		if got := runExecutableSource(t, backend, code); got != "42\n" {
			t.Fatal(got)
		}
		after, _, err := Encode(decoded)
		if err != nil || !bytes.Equal(before, after) {
			t.Fatal("record emission mutated KIR")
		}
	}
	// Empty and nested records are comparable at the KIR level. Source-level
	// checking and lowering have separate frontend differential evidence.
	typ := RecordType([]RecordField{{"empty", RecordType(nil)}, {"rows", ArrayType(2, m.Functions[0].Body[0].Type)}})
	left, right := ownedVar("a", typ), ownedVar("b", typ)
	equal := effectBinary("==", TypeBool, left, right)
	f := &m.Functions[0]
	f.Result = TypeBool
	f.Body = []Statement{{Op: "declare", Type: typ, Name: "a"}, {Op: "declare", Type: typ, Name: "b"}, ownedReturn(equal)}
	for _, backend := range []Backend{BackendGo, BackendCPP} {
		code, err := EmitExecutable(m, backend)
		if err != nil {
			t.Fatal(err)
		}
		if got := runExecutableSource(t, backend, code); got != "true\n" {
			t.Fatal(got)
		}
	}
}

func TestRecordValidationBoundaries(t *testing.T) {
	for _, typ := range []Type{
		`record:null`, `record:[ ]`, `record:[]ignored`, `record:[{"name":"x","type":"i64","other":0}]`,
		RecordType([]RecordField{{"x", TypeI64}, {"x", TypeI64}}),
		RecordType([]RecordField{{"_", TypeI64}}), RecordType([]RecordField{{"x;bad", TypeI64}}),
		RecordType([]RecordField{{"x", TypeVoid}}),
		RecordType([]RecordField{{"x", ArrayType(1, OwnedScalarType(TypeI64))}}),
	} {
		if _, ok := RecordInfo(typ); ok {
			t.Errorf("accepted %s", typ)
		}
	}
	fields := []RecordField{{"z", TypeI64}, {"a", TypeBool}}
	typ := RecordType(fields)
	if fields[0].Name != "z" || typ != RecordType([]RecordField{fields[1], fields[0]}) {
		t.Fatal("layout is not canonical or input changed")
	}
	for _, mutate := range []func(*Module){
		func(m *Module) { m.Functions[0].Body[1].Fields = nil },
		func(m *Module) { m.Functions[0].Body[1].Fields = []string{"missing"} },
		func(m *Module) { m.Functions[0].Body[1].Fields = []string{"value", "field"} },
		func(m *Module) { m.Functions[0].Body[1].Name = "missing" },
		func(m *Module) { m.Functions[0].Body[1].Value = nil },
		func(m *Module) { m.Functions[0].Body[1].Value.Type = TypeBool },
		func(m *Module) { m.Functions[0].Body[2].Value.Name = "flag" },
		func(m *Module) { m.Functions[0].Body[2].Value.Fields = []string{"flag"} },
		func(m *Module) { m.Functions[0].Body[0].Fields = []string{"flag"} },
		func(m *Module) { m.Functions[0].Result = m.Functions[0].Body[0].Type },
	} {
		m := testRecordModule()
		mutate(&m)
		if Validate(m) == nil {
			t.Fatal("invalid record accepted")
		}
	}
	for _, e := range []Expression{
		{Op: "record-new", Type: typ},
		{Op: "record-new", Type: typ, Fields: []string{"z", "z"}, Arguments: []Expression{effectConstant(0), effectConstant(0)}},
		{Op: "record-new", Type: RecordType([]RecordField{{"x", TypeI8}}), Fields: []string{"x"}, Arguments: []Expression{{Op: "constant", Type: TypeConstInt, Value: "128"}}},
		{Op: "record-field", Type: TypeI64},
	} {
		if validateExpression(Function{}, e, nil, nil, nil) == nil {
			t.Fatal("invalid construction/read accepted")
		}
	}
	for _, foreignType := range []Type{typ, ArrayType(1, typ)} {
		m := foreignVoidModule()
		m.Functions[0].Parameters[0].Type = foreignType
		if Validate(m) == nil {
			t.Fatal("foreign record layout boundary lost")
		}
	}
}
