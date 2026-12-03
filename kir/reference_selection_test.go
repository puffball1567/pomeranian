package kir

import (
	"bytes"
	"slices"
	"strings"
	"testing"
)

func selectedReferenceModule(element Type, nullable bool) Module {
	m := fieldReferenceModule(element, "mutable")
	f := &m.Functions[2]
	record := f.Body[0]
	second := record
	second.Name = "s"
	typ := record.Type
	field := func(name string) Expression {
		return projectedField(ownedVar(name, typ), "owner", OwnedScalarType(element))
	}
	right := scalarRefNew(field("s"))
	if nullable {
		right = Expression{Op: "ref-nil", Type: ScalarRefType(element)}
	}
	choice := selectValue(effectBool(false), scalarRefNew(field("r")), right)
	f.Body = []Statement{record, second, scalarRefDeclaration("view", choice), scalarRefDeclaration("alias", ownedVar("view", choice.Type)), ownedReturn(ownedCall("read_view", element, ownedVar("alias", choice.Type)))}
	return m
}

func TestReferenceSelectionTransport(t *testing.T) {
	for _, element := range ownedTestTypes {
		for _, nullable := range []bool{false, true} {
			m := selectedReferenceModule(element, nullable)
			data, _, err := Encode(m)
			if err != nil {
				t.Fatal(element, nullable, err)
			}
			decoded, err := Decode(data)
			if err != nil {
				t.Fatal(err)
			}
			again, _, err := Encode(decoded)
			if err != nil || !bytes.Equal(data, again) {
				t.Fatal("selection transport", err)
			}
			cpp, err := EmitCPP(decoded)
			if err != nil || !strings.Contains(string(cpp), ".borrow()") {
				t.Fatal("selection emission", err)
			}
		}
	}
}

func TestReferenceSelectionOrigins(t *testing.T) {
	m := selectedReferenceModule(TypeI64, false)
	choice := *m.Functions[2].Body[2].Value
	flow := ownershipFlow{references: map[string]referenceOrigins{}}
	roots, err := scalarReferenceRoots(choice, &flow)
	if err != nil || !slices.Equal(roots, referenceOrigins{"r", "s"}) {
		t.Fatal(roots, err)
	}
	flow.references["view"] = roots
	alias := ownedVar("view", choice.Type)
	nested := selectValue(effectBool(true), alias, selectValue(effectBool(false), choice.Arguments[1], Expression{Op: "ref-nil", Type: choice.Type}))
	nestedRoots, err := scalarReferenceRoots(nested, &flow)
	if err != nil || !slices.Equal(nestedRoots, roots) || !slices.Equal(flow.references["view"], referenceOrigins{"r", "s"}) {
		t.Fatal("union changed alias origins", nestedRoots, flow, err)
	}
	copied := copyOwnershipFlow(flow)
	copied.references["view"] = referenceOrigins{"elsewhere"}
	if !slices.Equal(flow.references["view"], roots) {
		t.Fatal("flow copy changed outer mapping")
	}
	for _, name := range []string{"r", "s"} {
		if validateOwnerNotObserved(name, &flow) == nil {
			t.Fatal("candidate owner not frozen", name)
		}
	}
	if err := validateOwnerNotObserved("independent", &flow); err != nil {
		t.Fatal(err)
	}
}

func TestReferenceSelectionLifetime(t *testing.T) {
	for _, root := range []string{"r", "s"} {
		for _, nullable := range []bool{false, true} {
			m := selectedReferenceModule(TypeI64, nullable)
			f := &m.Functions[2]
			replacement := *f.Body[0].Value
			statement := ownedAssign(root, replacement)
			f.Body = append(f.Body[:4], statement, f.Body[4])
			err := Validate(m)
			if nullable && root == "s" {
				if err != nil {
					t.Fatal("unobserved independent root", err)
				}
			} else if err == nil || !strings.Contains(err.Error(), "live read-only reference") {
				t.Fatal(root, nullable, err)
			}
		}
	}
	// Conditional temporaries still expose all candidate borrows to their caller.
	m := selectedReferenceModule(TypeI64, false)
	f := &m.Functions[2]
	typ := f.Body[0].Type
	choice := *f.Body[2].Value
	both := Function{Name: "Both", Symbol: "both", Parameters: []Value{{Name: "v", Type: choice.Type}, {Name: "record", Type: typ}}, Result: TypeI64, Body: []Statement{ownedDeclare("taken", ownedVar("record", typ)), ownedReturn(ownedRead(projectedField(ownedVar("taken", typ), "owner", OwnedScalarType(TypeI64))))}}
	m.Functions = append(m.Functions, both)
	f = &m.Functions[2]
	f.Body = []Statement{f.Body[0], f.Body[1], ownedReturn(ownedCall("both", TypeI64, choice, ownedVar("s", typ)))}
	if err := Validate(m); err == nil || !strings.Contains(err.Error(), "incompatible within one expression") {
		t.Fatal("transient selection hid alias", err)
	}
}

func TestReferenceSelectionScope(t *testing.T) {
	m := selectedReferenceModule(TypeI64, false)
	f := &m.Functions[2]
	choice := f.Body[2]
	f.Body = []Statement{f.Body[0], f.Body[1], {Op: "block", Body: []Statement{choice, f.Body[3]}}, ownedAssign("r", *f.Body[0].Value), ownedAssign("s", *f.Body[1].Value), ownedReturn(Expression{Op: "constant", Type: TypeI64, Value: "42"})}
	if err := Validate(m); err != nil {
		t.Fatal("candidate borrows did not end", err)
	}
}

func TestReferenceSelectionConsumedGuard(t *testing.T) {
	m := selectedReferenceModule(TypeI64, false)
	typ := m.Functions[2].Body[0].Type
	kill := Function{Name: "ConsumeGuard", Symbol: "consume_guard", Parameters: []Value{{Name: "record", Type: typ}}, Result: TypeBool, Body: []Statement{ownedDeclare("taken", ownedVar("record", typ)), ownedReturn(effectBool(true))}}
	m.Functions = append(m.Functions, kill)
	f := &m.Functions[2]
	choice := *f.Body[2].Value
	choice.Arguments = append([]Expression(nil), choice.Arguments...)
	choice.Arguments[0] = ownedCall("consume_guard", TypeBool, ownedVar("r", typ))
	f.Body[2] = scalarRefDeclaration("view", choice)
	if err := Validate(m); err == nil || !strings.Contains(err.Error(), "used after consume") {
		t.Fatal("selection guard invalidated a candidate origin", err)
	}
}
