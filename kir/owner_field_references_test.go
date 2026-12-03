package kir

import (
	"bytes"
	"strings"
	"testing"
)

func fieldReferenceModule(element Type, kind string) Module {
	owner, ref := OwnedScalarType(element), ScalarRefType(element)
	typ := RecordType([]RecordField{{"owner", owner}, {"other", owner}, {"tag", TypeI64}})
	payload := Expression{Op: "constant", Type: element, Value: "1"}
	if element == TypeBool {
		payload.Value = "true"
	}
	ctor := Expression{Op: "record-new", Type: typ, Fields: []string{"owner", "other", "tag"}, Arguments: []Expression{ownedNew(payload), ownedNew(payload), {Op: "constant", Type: TypeI64, Value: "7"}}}
	r := ownedVar("r", typ)
	field := projectedField(r, "owner", owner)
	view := ownedVar("view", ref)
	snapshot := Expression{Op: "ref-read", Type: scalarRefReadType(element), Arguments: []Expression{ownedVar("v", ref)}}
	read := Function{Name: "ReadView", Symbol: "read_view", Parameters: []Value{{Name: "v", Type: ref}}, Result: element, Body: []Statement{ownedReturn(projectedField(snapshot, "value", element))}}
	observe := Function{Name: "Observe", Symbol: "observe", Parameters: []Value{{Name: "r", Type: typ}}, Result: element, Body: []Statement{scalarRefDeclaration("view", scalarRefNew(field)), ownedReturn(ownedCall("read_view", element, view))}}
	if kind == "borrowed" {
		observe.Parameters[0].Ownership = OwnershipBorrow
	}
	if kind == "forwarded" {
		observe.Body = []Statement{observe.Body[0], scalarRefDeclaration("copy", view), ownedReturn(ownedCall("read_view", element, ownedVar("copy", ref)))}
	}
	entry := Function{Name: "Entry", Symbol: "entry", Result: element, ExportC: true, Body: []Statement{ownedDeclare("r", ctor)}}
	if kind == "mutable" || kind == "const" {
		entry.Body = append(entry.Body, scalarRefDeclaration("view", scalarRefNew(field)), ownedReturn(ownedCall("read_view", element, view)))
		entry.Body[0].ReadOnly = kind == "const"
	} else {
		entry.Body = append(entry.Body, ownedReturn(ownedCall("observe", element, r)))
	}
	return Module{Version: Version, Name: "field_references", Memory: MemoryHosted, Entry: "entry", Functions: []Function{read, observe, entry}}
}

func TestOwnerFieldReferencesTransport(t *testing.T) {
	for _, element := range ownedTestTypes {
		for _, kind := range []string{"mutable", "const", "borrowed", "forwarded"} {
			m := fieldReferenceModule(element, kind)
			if InferOwnership(m).Functions[1].Parameters[0].Ownership != OwnershipBorrow {
				t.Fatal("field observation must borrow its record")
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
				t.Fatal("unstable field reference transport", err)
			}
			cpp, err := EmitCPP(decoded)
			if err != nil || !strings.Contains(string(cpp), ").borrow()") {
				t.Fatal("field reference must borrow existing storage", err)
			}
		}
	}
}

func TestOwnerFieldReferencesLifetime(t *testing.T) {
	for _, tc := range []struct {
		name, want string
		change     func(*Module) Statement
	}{
		{"payload write", "live read-only reference", func(m *Module) Statement {
			typ := m.Functions[1].Parameters[0].Type
			return ownedDiscard(ownedWrite(projectedField(ownedVar("r", typ), "owner", OwnedScalarType(TypeI64)), Expression{Op: "constant", Type: TypeI64, Value: "4"}))
		}},
		{"other field write", "live read-only reference", func(m *Module) Statement {
			typ := m.Functions[1].Parameters[0].Type
			return ownedDiscard(ownedWrite(projectedField(ownedVar("r", typ), "other", OwnedScalarType(TypeI64)), Expression{Op: "constant", Type: TypeI64, Value: "4"}))
		}},
		{"field replacement", "live read-only reference", func(m *Module) Statement {
			typ := m.Functions[1].Parameters[0].Type
			rhs := ownedNew(Expression{Op: "constant", Type: TypeI64, Value: "4"})
			return Statement{Op: "value-set", Name: "r", Type: typ, Path: []ValueStep{{Field: "owner"}}, Value: &rhs}
		}},
		{"metadata write", "live read-only reference", func(m *Module) Statement {
			typ := m.Functions[1].Parameters[0].Type
			rhs := Expression{Op: "constant", Type: TypeI64, Value: "4"}
			return Statement{Op: "record-set", Name: "r", Type: typ, Fields: []string{"tag"}, Value: &rhs}
		}},
		{"whole transfer", "live read-only reference", func(m *Module) Statement {
			return ownedDeclare("taken", ownedVar("r", m.Functions[1].Parameters[0].Type))
		}},
		{"whole replacement", "live read-only reference", func(m *Module) Statement { return ownedAssign("r", *m.Functions[2].Body[0].Value) }},
	} {
		t.Run(tc.name, func(t *testing.T) {
			m := fieldReferenceModule(TypeI64, "mutable")
			f := &m.Functions[2]
			s := tc.change(&m)
			f.Body = append(f.Body[:2], s, f.Body[2])
			err := Validate(m)
			if err == nil || !strings.Contains(err.Error(), tc.want) {
				t.Fatalf("got %v; want %q", err, tc.want)
			}
		})
	}
	for _, selected := range []bool{false, true} {
		m := fieldReferenceModule(TypeI64, "mutable")
		typ := m.Functions[1].Parameters[0].Type
		base := *m.Functions[2].Body[0].Value
		if selected {
			base = selectValue(effectBool(true), ownedVar("r", typ), ownedVar("r", typ))
		}
		ref := scalarRefNew(projectedField(base, "owner", OwnedScalarType(TypeI64)))
		m.Functions[2].Body[1] = scalarRefDeclaration("view", ref)
		if err := Validate(m); err == nil || !strings.Contains(err.Error(), "matching Box variable") {
			t.Fatal("unstable field origin accepted", selected, err)
		}
	}
}

func TestOwnerFieldReferencesScopeAndStaging(t *testing.T) {
	m := fieldReferenceModule(TypeI64, "mutable")
	f := &m.Functions[2]
	view := f.Body[1]
	typ := f.Body[0].Type
	rhs := ownedNew(Expression{Op: "constant", Type: TypeI64, Value: "42"})
	write := Statement{Op: "value-set", Name: "r", Type: typ, Path: []ValueStep{{Field: "owner"}}, Value: &rhs}
	field := projectedField(ownedVar("r", typ), "owner", rhs.Type)
	transient := ownedCall("read_view", TypeI64, scalarRefNew(field))
	f.Body = []Statement{f.Body[0], {Op: "block", Body: []Statement{view, scalarRefDeclaration("alias", ownedVar("view", ScalarRefType(TypeI64)))}}, write, ownedDiscard(transient), write, ownedReturn(transient)}
	if err := Validate(m); err != nil {
		t.Fatal("lexical/transient borrow failed to end", err)
	}
	if !conditionalBoxArgument(transient) || !cppValueSequenceArgument(transient) {
		t.Fatal("scalar reference observation lost checked staging")
	}
	flow := ownershipFlow{references: map[string]referenceOrigins{}}
	root, err := scalarReferenceRoots(scalarRefNew(field), &flow)
	if err != nil || len(root) != 1 || root[0] != "r" {
		t.Fatal("field reference lost whole-record origin", root, err)
	}
}
