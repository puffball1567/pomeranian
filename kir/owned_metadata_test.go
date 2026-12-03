package kir

import (
	"bytes"
	"strings"
	"testing"
)

func ownedMetadataModule(element Type, kind string) Module {
	owner := OwnedScalarType(element)
	typ := RecordType([]RecordField{{"owner", owner}, {"tag", TypeI64}, {"rows", ArrayType(2, TypeI64)}})
	payload := Expression{Op: "constant", Type: element, Value: "1"}
	if element == TypeBool {
		payload.Value = "true"
	}
	number := Expression{Op: "constant", Type: TypeI64, Value: "2"}
	rows := Expression{Op: "array-new", Type: ArrayType(2, TypeI64), Arguments: []Expression{number, number}}
	ctor := Expression{Op: "record-new", Type: typ, Fields: []string{"owner", "tag", "rows"}, Arguments: []Expression{ownedNew(payload), number, rows}}
	write := Statement{Op: kind, Name: "r", Type: typ, Value: &number}
	if kind == "record-set" {
		write.Fields = []string{"tag"}
	} else {
		write.Path = []ValueStep{{Field: "tag"}}
	}
	if kind == "value-update" {
		write.Operator = "+"
	}
	r := ownedVar("r", typ)
	tag := projectedField(r, "tag", TypeI64)
	mutate := Function{Name: "Mutate", Symbol: "mutate", Parameters: []Value{{Name: "r", Type: typ}}, Result: TypeI64, Body: []Statement{write, ownedReturn(tag)}}
	forward := Function{Name: "Forward", Symbol: "forward", Parameters: []Value{{Name: "r", Type: typ}}, Result: TypeI64, Body: []Statement{ownedReturn(ownedCall("mutate", TypeI64, r))}}
	entry := Function{Name: "Entry", Symbol: "entry", ExportC: true, Result: element, Body: []Statement{ownedDeclare("r", ctor), ownedDiscard(ownedCall("forward", TypeI64, r)), ownedReturn(ownedRead(projectedField(r, "owner", owner)))}}
	return Module{Version: Version, Name: "owner_metadata", Memory: MemoryHosted, Entry: "entry", Functions: []Function{forward, mutate, entry}}
}

func TestOwnedMetadataTransport(t *testing.T) {
	for _, element := range ownedTestTypes {
		for _, kind := range []string{"record-set", "value-set", "value-update"} {
			m := ownedMetadataModule(element, kind)
			for _, f := range InferOwnership(m).Functions {
				if f.Name != "Entry" && f.Parameters[0].Ownership != OwnershipBorrowMut {
					t.Fatal("metadata update must infer mutable borrow", element, kind, f.Name)
				}
			}
			data, _, err := Encode(m)
			if err != nil {
				t.Fatal(element, kind, err)
			}
			decoded, err := Decode(data)
			if err != nil {
				t.Fatal(err)
			}
			again, _, err := Encode(decoded)
			if err != nil || !bytes.Equal(data, again) {
				t.Fatal("unstable metadata transport", err)
			}
			if _, err := EmitCPP(decoded); err != nil {
				t.Fatal(err)
			}
		}
	}
}

func TestOwnedMetadataValidation(t *testing.T) {
	for _, tc := range []struct {
		name, want string
		edit       func(*Module)
	}{
		{"readonly local", "read-only local", func(m *Module) { m.Functions[2].Body[0].ReadOnly = true }},
		{"readonly parameter", "read-only borrow", func(m *Module) { m.Functions[1].Parameters[0].Ownership = OwnershipBorrow }},
		{"moved root", "used after consume", func(m *Module) {
			f := &m.Functions[1]
			r := ownedVar("r", f.Parameters[0].Type)
			f.Body = append([]Statement{ownedDeclare("taken", r)}, f.Body...)
		}},
		{"readonly owner replacement", "read-only borrow", func(m *Module) {
			m.Functions[1].Parameters[0].Ownership = OwnershipBorrow
			s := &m.Functions[1].Body[0]
			s.Path = []ValueStep{{Field: "owner"}}
			e := ownedNew(*s.Value)
			s.Value = &e
		}},
		{"missing field", "invalid field/index path", func(m *Module) { m.Functions[1].Body[0].Path = []ValueStep{{Field: "missing"}} }},
		{"nested self mutation", "cannot mutate or consume", func(m *Module) {
			f := &m.Functions[1]
			e := ownedCall("forward", TypeI64, ownedVar("r", f.Parameters[0].Type))
			f.Body[0].Value = &e
		}},
		{"self consumption", "cannot mutate or consume", func(m *Module) {
			typ := m.Functions[1].Parameters[0].Type
			r := ownedVar("r", typ)
			m.Functions = append(m.Functions, Function{Name: "Take", Symbol: "take", Parameters: []Value{{Name: "r", Type: typ}}, Result: TypeI64, Body: []Statement{ownedDeclare("taken", r), ownedReturn(projectedField(ownedVar("taken", typ), "tag", TypeI64))}})
			e := ownedCall("take", TypeI64, r)
			m.Functions[1].Body[0].Value = &e
		}},
		{"mutating selector", "cannot mutate or consume", func(m *Module) {
			f := &m.Functions[1]
			index := ownedCall("forward", TypeI64, ownedVar("r", f.Parameters[0].Type))
			f.Body[0].Path = []ValueStep{{Field: "rows"}, pathIndex(index)}
		}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			m := ownedMetadataModule(TypeI64, "value-set")
			tc.edit(&m)
			err := Validate(m)
			if err == nil || !strings.Contains(err.Error(), tc.want) {
				t.Fatalf("got %v; want %q", err, tc.want)
			}
		})
	}
}

func TestOwnedMetadataRHSReads(t *testing.T) {
	for _, kind := range []string{"record-set", "value-set", "value-update"} {
		m := ownedMetadataModule(TypeI64, kind)
		f := &m.Functions[1]
		read := projectedField(ownedVar("r", f.Parameters[0].Type), "tag", TypeI64)
		f.Body[0].Value = &read
		if err := Validate(m); err != nil {
			t.Fatal("ordered metadata read rejected", kind, err)
		}
	}
}
