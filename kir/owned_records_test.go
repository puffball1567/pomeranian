package kir

import (
	"strings"
	"testing"
)

func ownedRecordModule() Module {
	owner := ownedNew(effectConstant(7))
	typ := RecordType([]RecordField{{"p", owner.Type}, {"n", TypeU32}})
	value := Expression{Op: "record-new", Type: typ, Fields: []string{"p", "n"}, Arguments: []Expression{owner, effectConstant(9)}}
	read := ownedRead(Expression{Op: "record-field", Type: owner.Type, Name: "p", Arguments: []Expression{ownedVar("r", typ)}})
	return Module{Version: Version, Memory: MemoryHosted, Name: "owner_record", Entry: "result", Functions: []Function{
		{Name: "Read", Symbol: "read", Parameters: []Value{{Name: "r", Type: typ}}, Result: TypeU32, Body: []Statement{ownedReturn(read)}},
		{Name: "Pass", Symbol: "pass", Parameters: []Value{{Name: "r", Type: typ}}, Result: typ, Body: []Statement{ownedReturn(ownedVar("r", typ))}},
		{Name: "result", Symbol: "result", ExportC: true, Result: TypeU32, Body: []Statement{ownedDeclare("r", value), ownedReturn(ownedCall("read", TypeU32, ownedVar("r", typ)))}},
	}}
}

func TestOwnedRecordValidation(t *testing.T) {
	m := ownedRecordModule()
	typ := m.Functions[0].Parameters[0].Type
	if err := Validate(m); err != nil {
		t.Fatal(err)
	}
	if !isMoveOnly(typ) || comparableValueType(typ) || validArrayElementType(typ) || functionValueSlot(typ) || libraryValue(typ) {
		t.Fatal("owner record escaped its move-only storage constraints")
	}
	if isRecord(RecordType([]RecordField{{"inner", typ}})) || isArray(ArrayType(1, typ)) {
		t.Fatal("nested owning storage accepted without a lifetime model")
	}
	inferred := InferOwnership(m)
	if inferred.Functions[0].Parameters[0].Ownership != OwnershipBorrow || inferred.Functions[1].Parameters[0].Ownership != OwnershipConsume {
		t.Fatal("aggregate inference lost borrow or consume mode")
	}
	if _, err := EmitGo(m, "generated"); err == nil {
		t.Fatal("owning records accepted without C++ output")
	}
	for _, c := range []struct {
		name, diagnostic string
		mutate           func(*Module)
	}{
		{"heap policy", "hosted", func(m *Module) { m.Memory = "" }},
		{"value parameter", "requires borrow or consume", func(m *Module) { m.Functions[0].Parameters[0].Ownership = OwnershipValue }},
		{"mutable borrowed return", "cannot be consumed", func(m *Module) { m.Functions[1].Parameters[0].Ownership = OwnershipBorrowMut }},
		{"borrowed return", "cannot be consumed", func(m *Module) { m.Functions[1].Parameters[0].Ownership = OwnershipBorrow }},
		{"default owner", "requires initialization", func(m *Module) { m.Functions[2].Body[0].Value = nil }},
		{"discard existing owner", "requires a fresh", func(m *Module) {
			f := &m.Functions[2]
			value := ownedVar("r", typ)
			f.Body = append(f.Body[:1], Statement{Op: "discard", Value: &value}, f.Body[1])
		}},
		{"after move", "used after consume", func(m *Module) {
			f := &m.Functions[2]
			f.Body = append(f.Body[:1], ownedDeclare("taken", ownedCall("pass", typ, ownedVar("r", typ))), f.Body[1])
		}},
		{"partial extraction", "partial moves", func(m *Module) {
			f := &m.Functions[2]
			field := Expression{Op: "record-field", Type: OwnedScalarType(TypeU32), Name: "p", Arguments: []Expression{ownedVar("r", typ)}}
			f.Body = append(f.Body[:1], ownedDeclare("taken", field), ownedReturn(ownedRead(ownedVar("taken", field.Type))))
		}},
		{"readonly record metadata write", "read-only local", func(m *Module) {
			f := &m.Functions[2]
			f.Body[0].ReadOnly = true
			value := effectConstant(1)
			f.Body = append(f.Body[:1], Statement{Op: "record-set", Name: "r", Type: typ, Fields: []string{"n"}, Value: &value}, f.Body[1])
		}},
		{"readonly mixed metadata write", "read-only local", func(m *Module) {
			f := &m.Functions[2]
			f.Body[0].ReadOnly = true
			value := effectConstant(1)
			f.Body = append(f.Body[:1], Statement{Op: "value-set", Name: "r", Type: typ, Path: []ValueStep{{Field: "n"}}, Value: &value}, f.Body[1])
		}},
		{"read after record spread", "used after consume", func(m *Module) {
			f := &m.Functions[2]
			spread := Expression{Op: "record-merge", Type: typ, Arguments: []Expression{ownedVar("r", typ)}}
			f.Body = append(f.Body[:1], ownedDeclare("taken", spread), f.Body[1])
		}},
	} {
		t.Run(c.name, func(t *testing.T) {
			m := ownedRecordModule()
			c.mutate(&m)
			if err := Validate(m); err == nil || !strings.Contains(err.Error(), c.diagnostic) {
				t.Fatalf("validation=%v, want %q", err, c.diagnostic)
			}
		})
	}

	// Even a signature with no allocating body requires hosted metadata.
	m = Module{Version: Version, Name: "signature_owner", Entry: "result", Functions: []Function{
		{Name: "Unused", Symbol: "unused", Parameters: []Value{{Name: "r", Type: typ}}, Result: TypeU32, Body: []Statement{ownedReturn(effectConstant(1))}},
		{Name: "result", Symbol: "result", ExportC: true, Result: TypeU32, Body: []Statement{ownedReturn(effectConstant(0))}},
	}}
	if err := Validate(m); err == nil || !strings.Contains(err.Error(), "hosted") {
		t.Fatalf("owner signature bypassed memory policy: %v", err)
	}
}

func TestOwnedRecordConstructionTransfersFields(t *testing.T) {
	m := ownedRecordModule()
	owner := OwnedScalarType(TypeU32)
	typ := m.Functions[0].Parameters[0].Type
	f := Function{Name: "Pack", Symbol: "pack", Parameters: []Value{{Name: "p", Type: owner}}, Result: typ}
	value := Expression{Op: "record-new", Type: typ, Fields: []string{"p", "n"}, Arguments: []Expression{ownedVar("p", owner), effectConstant(9)}}
	f.Body = []Statement{ownedReturn(value)}
	m.Functions = append(m.Functions, f)
	if err := Validate(m); err != nil {
		t.Fatal(err)
	}
	if InferOwnership(m).Functions[3].Parameters[0].Ownership != OwnershipConsume {
		t.Fatal("storing an owner must consume its parameter")
	}
	m.Functions[3].Parameters[0].Ownership = OwnershipBorrow
	if err := Validate(m); err == nil || !strings.Contains(err.Error(), "cannot be stored") {
		t.Fatalf("borrowed field construction accepted: %v", err)
	}
}
