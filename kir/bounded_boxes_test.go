package kir

import (
	"strings"
	"testing"
)

func boundedBoxModule() Module {
	owner := BoundedBoxType(TypeU32)
	n := uint32(2)
	value := Expression{Op: "bounded-new", Type: owner, Arguments: []Expression{effectConstant(7)}}
	p := ownedVar("p", owner)
	read := Expression{Op: "bounded-read", Type: RecordType([]RecordField{{"ok", TypeBool}, {"value", TypeU32}}), Arguments: []Expression{p}}
	write := Expression{Op: "bounded-write", Type: TypeBool, Arguments: []Expression{p, effectConstant(8)}}
	return Module{Version: Version, Name: "bounded", Entry: "result", Memory: MemoryHosted, BoxSlots: &n, Functions: []Function{
		{Name: "read", Symbol: "read", Parameters: []Value{{Name: "p", Type: owner}}, Result: read.Type, Body: []Statement{ownedReturn(read)}},
		{Name: "write", Symbol: "write", Parameters: []Value{{Name: "p", Type: owner}}, Result: TypeBool, Body: []Statement{ownedReturn(write)}},
		{Name: "pass", Symbol: "pass", Parameters: []Value{{Name: "p", Type: owner}}, Result: owner, Body: []Statement{ownedReturn(p)}},
		{Name: "result", Symbol: "result", Result: TypeU32, ExportC: true, Body: []Statement{ownedDeclare("x", value), ownedReturn(effectConstant(1))}},
	}}
}

func TestBoundedBoxesValidation(t *testing.T) {
	m := boundedBoxModule()
	if err := Validate(m); err != nil {
		t.Fatal(err)
	}
	for i, want := range []OwnershipMode{OwnershipBorrow, OwnershipBorrowMut, OwnershipConsume} {
		if got := InferOwnership(m).Functions[i].Parameters[0].Ownership; got != want {
			t.Fatalf("mode=%s want %s", got, want)
		}
	}
	typ := m.Functions[0].Parameters[0].Type
	if !isMoveOnly(typ) || validArrayElementType(typ) || functionValueSlot(typ) || libraryValue(typ) || isRecord(RecordType([]RecordField{{"p", typ}})) {
		t.Fatal("bounded owner escaped its storage restrictions")
	}
	for _, slots := range []uint32{0, 1, 2, 4096} {
		m.BoxSlots = &slots
		cpp, err := EmitCPP(m)
		if err != nil {
			t.Fatal(err)
		}
		if !strings.Contains(string(cpp), "kir_bounded_box<std::uint32_t>") {
			t.Fatal("missing bounded owner lowering")
		}
	}
	if _, err := EmitGo(m, "generated"); err == nil {
		t.Fatal("bounded pool accepted by Go")
	}
	encoded, _, err := Encode(m)
	if err != nil {
		t.Fatal(err)
	}
	decoded, err := Decode(encoded)
	if err != nil || decoded.BoxSlots == nil || *decoded.BoxSlots != 4096 {
		t.Fatalf("metadata roundtrip: %v", err)
	}
}

func TestBoundedBoxesRejections(t *testing.T) {
	for name, mutate := range map[string]func(*Module){
		"missing capacity":       func(m *Module) { m.BoxSlots = nil },
		"oversized pool":         func(m *Module) { n := uint32(4097); m.BoxSlots = &n },
		"not hosted":             func(m *Module) { m.Memory = "" },
		"value owner":            func(m *Module) { m.Functions[0].Parameters[0].Ownership = OwnershipValue },
		"immutable borrow write": func(m *Module) { m.Functions[1].Parameters[0].Ownership = OwnershipBorrow },
		"borrowed return":        func(m *Module) { m.Functions[2].Parameters[0].Ownership = OwnershipBorrow },
		"uninitialized":          func(m *Module) { m.Functions[3].Body[0].Value = nil },
		"after move": func(m *Module) {
			f := &m.Functions[3]
			typ := f.Body[0].Type
			f.Body = append(f.Body[:1], ownedDeclare("q", ownedVar("x", typ)), ownedDiscard(Expression{Op: "bounded-has", Type: TypeBool, Arguments: []Expression{ownedVar("x", typ)}}), f.Body[1])
		},
		"const write": func(m *Module) {
			f := &m.Functions[3]
			f.Body[0].ReadOnly = true
			f.Body = append(f.Body[:1], ownedDiscard(ownedCall("write", TypeBool, ownedVar("x", f.Body[0].Type))), f.Body[1])
		},
		"default discard": func(m *Module) {
			f := &m.Functions[3]
			f.Body = append(f.Body[:1], ownedDiscard(ownedVar("x", f.Body[0].Type)), f.Body[1])
		},
		"wrong payload": func(m *Module) { m.Functions[3].Body[0].Value.Arguments[0].Type = TypeBool },
		"temporary mutation": func(m *Module) {
			f := &m.Functions[3]
			*f.Body[1].Value = Expression{Op: "bounded-write", Type: TypeBool, Arguments: []Expression{*f.Body[0].Value, effectConstant(8)}}
			f.Result = TypeBool
		},
		"public result": func(m *Module) { m.Functions[2].ExportC = true },
	} {
		t.Run(name, func(t *testing.T) {
			m := boundedBoxModule()
			mutate(&m)
			if err := Validate(m); err == nil {
				t.Fatal("invalid bounded module accepted")
			}
		})
	}
	for _, typ := range []Type{BoundedBoxType(TypeC128), BoundedBoxType(TypeString), "bounded:u032"} {
		if isBoundedBox(typ) {
			t.Fatalf("invalid payload: %s", typ)
		}
	}
}
