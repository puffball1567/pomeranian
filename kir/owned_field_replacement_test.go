package kir

import (
	"bytes"
	"strings"
	"testing"
)

func fieldReplacementModule(element Type, op, kind string) Module {
	owner := OwnedScalarType(element)
	typ := RecordType([]RecordField{{"owner", owner}, {"tag", TypeI64}})
	value := Expression{Op: "constant", Type: element, Value: "1"}
	if element == TypeBool {
		value.Value = "true"
	}
	number := Expression{Op: "constant", Type: TypeI64, Value: "7"}
	ctor := Expression{Op: "record-new", Type: typ, Fields: []string{"owner", "tag"}, Arguments: []Expression{ownedNew(value), number}}
	r, p, q := ownedVar("r", typ), ownedVar("p", owner), ownedVar("q", owner)
	field := projectedField(r, "owner", owner)
	clone := Function{Name: "Clone", Symbol: "clone", Parameters: []Value{{Name: "p", Type: owner}}, Result: owner, Body: []Statement{ownedReturn(ownedNew(ownedRead(ownedVar("p", owner))))}}
	rhs := ownedNew(value)
	switch kind {
	case "variable":
		rhs = p
	case "factory":
		rhs = ownedCall("clone", owner, field)
	case "select":
		rhs = selectValue(ownedVar("flag", TypeBool), p, q)
	}
	write := Statement{Op: op, Name: "r", Type: typ, Value: &rhs}
	if op == "record-set" {
		write.Fields = []string{"owner"}
	} else {
		write.Path = []ValueStep{{Field: "owner"}}
	}
	store := Function{Name: "Store", Symbol: "store", Parameters: []Value{{Name: "r", Type: typ}, {Name: "p", Type: owner}, {Name: "q", Type: owner}, {Name: "flag", Type: TypeBool}}, Result: element, Body: []Statement{write, ownedReturn(ownedRead(field))}}
	entry := Function{Name: "Entry", Symbol: "entry", Result: element, ExportC: true, Body: []Statement{ownedDeclare("r", ctor), ownedDeclare("p", ownedNew(value)), ownedDeclare("q", ownedNew(value)), ownedReturn(ownedCall("store", element, r, p, q, effectBool(false)))}}
	return Module{Version: Version, Name: "field_replacement", Memory: MemoryHosted, Entry: "entry", Functions: []Function{clone, store, entry}}
}

func TestOwnedFieldReplacementTransport(t *testing.T) {
	for _, element := range ownedTestTypes {
		for _, op := range []string{"record-set", "value-set"} {
			for _, kind := range []string{"fresh", "variable", "factory", "select"} {
				m := fieldReplacementModule(element, op, kind)
				store := InferOwnership(m).Functions[1]
				if store.Parameters[0].Ownership != OwnershipBorrowMut {
					t.Fatal("replacement must borrow its containing record", element, op, kind)
				}
				if (kind == "variable" || kind == "select") && store.Parameters[1].Ownership != OwnershipConsume {
					t.Fatal("incoming whole Box must be consumed")
				}
				if kind == "select" && store.Parameters[2].Ownership != OwnershipConsume {
					t.Fatal("both possible input owners must be consumed by callers")
				}
				data, _, err := Encode(m)
				if err != nil {
					t.Fatal(element, op, kind, err)
				}
				decoded, err := Decode(data)
				if err != nil {
					t.Fatal(err)
				}
				again, _, err := Encode(decoded)
				if err != nil || !bytes.Equal(data, again) {
					t.Fatal("unstable replacement transport", err)
				}
				cpp, err := EmitCPP(decoded)
				if err != nil {
					t.Fatal(err)
				}
				if !strings.Contains(string(cpp), "= std::move(kir_replacement)") {
					t.Fatal("replacement must use move assignment")
				}
			}
		}
	}
}

func TestOwnedFieldReplacementValidation(t *testing.T) {
	for _, tc := range []struct {
		name, want string
		edit       func(*Module)
	}{
		{"readonly local", "read-only local", func(m *Module) { m.Functions[2].Body[0].ReadOnly = true }},
		{"readonly record borrow", "read-only borrow", func(m *Module) { m.Functions[1].Parameters[0].Ownership = OwnershipBorrow }},
		{"borrowed incoming", "cannot be consumed", func(m *Module) { m.Functions[1].Parameters[1].Ownership = OwnershipBorrow }},
		{"mutable borrowed incoming", "cannot be consumed", func(m *Module) { m.Functions[1].Parameters[1].Ownership = OwnershipBorrowMut }},
		{"partial incoming", "partial moves", func(m *Module) {
			s := &m.Functions[1].Body[0]
			e := projectedField(ownedVar("r", s.Type), "owner", s.Value.Type)
			s.Value = &e
		}},
		{"wrong payload", "matching whole Box", func(m *Module) {
			e := ownedNew(Expression{Op: "constant", Type: TypeBool, Value: "false"})
			m.Functions[1].Body[0].Value = &e
		}},
		{"compound owner update", "compound owner updates", func(m *Module) { s := &m.Functions[1].Body[0]; s.Op = "value-update"; s.Operator = "+" }},
		{"moved record", "used after consume", func(m *Module) {
			f := &m.Functions[1]
			f.Body = append([]Statement{ownedDeclare("taken", ownedVar("r", f.Parameters[0].Type))}, f.Body...)
		}},
		{"reuse incoming", "used after consume", func(m *Module) {
			f := &m.Functions[1]
			f.Body[1] = ownedReturn(ownedRead(ownedVar("p", f.Parameters[1].Type)))
		}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			m := fieldReplacementModule(TypeI64, "value-set", "variable")
			tc.edit(&m)
			err := Validate(m)
			if err == nil || !strings.Contains(err.Error(), tc.want) {
				t.Fatalf("got %v; want %q", err, tc.want)
			}
		})
	}
}

func TestOwnedFieldReplacementEmission(t *testing.T) {
	owner := OwnedScalarType(TypeI64)
	code := emitCPPOwnedFieldReplacement("record.F0", owner, ownedVar("p", owner), "input")
	if strings.Count(code, "std::move(input)") != 1 || strings.Index(code, "kir_replacement =") > strings.Index(code, "record.F0 =") {
		t.Fatal("incoming owner must be prepared before replacement", code)
	}
}
