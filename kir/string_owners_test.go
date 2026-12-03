package kir

import (
	"bytes"
	"testing"
)

func stringOwnerModule() Module {
	m := smallOwnedModule()
	var changeType func(Type) Type
	changeType = func(t Type) Type {
		switch t {
		case TypeU32:
			return TypeString
		case OwnedScalarType(TypeU32):
			return OwnedScalarType(TypeString)
		}
		return t
	}
	var expression func(*Expression)
	expression = func(e *Expression) {
		if e.Type == TypeU32 && e.Op == "constant" {
			e.Op, e.Value = "string-literal", "68656c6c6f00ff"
		}
		e.Type = changeType(e.Type)
		for i := range e.Arguments {
			expression(&e.Arguments[i])
		}
	}
	for i := range m.Functions {
		f := &m.Functions[i]
		f.Result = changeType(f.Result)
		f.ExportC = false
		for j := range f.Parameters {
			f.Parameters[j].Type = changeType(f.Parameters[j].Type)
		}
		for j := range f.Body {
			s := &f.Body[j]
			s.Type = changeType(s.Type)
			if s.Value != nil {
				expression(s.Value)
			}
		}
	}
	m.Entry = "string_entry"
	m.Functions = append(m.Functions, Function{Name: "entry", Symbol: m.Entry, ExportC: true, Result: TypeI64, Body: []Statement{ownedReturn(Expression{Op: "constant", Type: TypeI64, Value: "42"})}})
	return m
}

func TestStringOwnerContracts(t *testing.T) {
	m := stringOwnerModule()
	if !isOwnedScalar(OwnedScalarType(TypeString)) || !isScalarRef(ScalarRefType(TypeString)) {
		t.Fatal("string owner/reference not recognized")
	}
	for _, typ := range []Type{OwnedScalarType(TypeString), ScalarRefType(TypeString), DynamicArrayType(OwnedScalarType(TypeString)), RecordType([]RecordField{{Name: "text", Type: OwnedScalarType(TypeString)}})} {
		if !typeUsesStrings(typ) {
			t.Fatal("string payload hidden", typ)
		}
	}
	if isBoundedBox(BoundedBoxType(TypeString)) || isSharedHandle(SharedBoxType(TypeString)) || managedScalarPayload(TypeString) {
		t.Fatal("string escaped scalar-only profiles")
	}
	data, _, err := Encode(m)
	if err != nil {
		t.Fatal(err)
	}
	decoded, err := Decode(data)
	if err != nil {
		t.Fatal(err)
	}
	cpp, err := EmitCPP(decoded)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Contains(cpp, []byte("#include <string>")) || !bytes.Contains(cpp, []byte("T(std::move(value))")) {
		t.Fatal("string profile or payload move omitted")
	}
	m.Memory = ""
	if err := Validate(m); err == nil {
		t.Fatal("string owner without hosted policy accepted")
	}
}

func TestStringOwnerSignatureProfile(t *testing.T) {
	for _, typ := range []Type{OwnedScalarType(TypeString), ScalarRefType(TypeString), DynamicArrayType(OwnedScalarType(TypeString))} {
		m := testRecordModule()
		m.Memory = MemoryHosted
		f := Function{Name: "Unused", Symbol: "unused_string_owner", Result: TypeVoid, Parameters: []Value{{Name: "p", Type: typ, Ownership: OwnershipBorrow}}, Body: []Statement{{Op: "return"}}}
		if isScalarRef(typ) {
			f.Parameters[0].Ownership = OwnershipValue
		}
		m.Functions = append(m.Functions, f)
		cpp, err := EmitCPP(m)
		if err != nil {
			t.Fatal(typ, err)
		}
		if !bytes.Contains(cpp, []byte("#include <string>")) {
			t.Fatal("signature-only string header omitted", typ)
		}
	}
}
