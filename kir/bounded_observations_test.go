package kir

import (
	"bytes"
	"strings"
	"testing"
)

func TestBoundedObservationsTransport(t *testing.T) {
	for _, element := range []Type{TypeBool, TypeI8, TypeI16, TypeI32, TypeI64, TypeU8, TypeU16, TypeU32, TypeU64} {
		owner := BoundedBoxType(element)
		value := Expression{Op: "constant", Type: element, Value: "1"}
		if element == TypeBool {
			value.Value = "true"
		}
		ctor := Expression{Op: "bounded-new", Type: owner, Arguments: []Expression{value}}
		checked := RecordType([]RecordField{{"ok", TypeBool}, {"value", element}})
		for _, receiver := range []Expression{ctor, selectValue(effectBool(false), ctor, ctor)} {
			read := Expression{Op: "bounded-read", Type: checked, Arguments: []Expression{receiver}}
			has := Expression{Op: "bounded-has", Type: TypeBool, Arguments: []Expression{receiver}}
			for _, e := range []Expression{read, has} {
				if err := validateBoundedBoxExpression(e); err != nil {
					t.Fatal(element, err)
				}
				if !conditionalBoxArgument(e) || !cppValueSequenceArgument(e) || !cppOrderedOperand(e) {
					t.Fatal("temporary observation lost value staging", element, e.Op)
				}
			}
			slots := uint32(1)
			result := Expression{Op: "record-field", Type: element, Name: "value", Arguments: []Expression{read}}
			m := Module{Version: Version, Name: "bounded_observation", Memory: MemoryHosted, BoxSlots: &slots, Entry: "entry", Functions: []Function{{Name: "Entry", Symbol: "entry", ExportC: true, Result: element, Body: []Statement{ownedReturn(result)}}}}
			data, _, err := Encode(m)
			if err != nil {
				t.Fatal(element, err)
			}
			decoded, err := Decode(data)
			if err != nil {
				t.Fatal(err)
			}
			again, _, err := Encode(decoded)
			if err != nil || !bytes.Equal(data, again) {
				t.Fatal("unstable bounded observation transport", err)
			}
			if _, err = EmitCPP(decoded); err != nil {
				t.Fatal(err)
			}
		}
	}
}

func TestBoundedObservationsBoundaries(t *testing.T) {
	owner := BoundedBoxType(TypeI64)
	checked := RecordType([]RecordField{{"ok", TypeBool}, {"value", TypeI64}})
	for _, receiver := range []Expression{
		{Op: "record-field", Type: owner, Name: "p"},
		{Op: "intrinsic", Type: owner, Intrinsic: CPPMoveIntrinsic},
		{Op: "variable", Type: OwnedScalarType(TypeI64), Name: "p"},
		{Op: "variable", Type: ScalarRefType(TypeI64), Name: "p"},
	} {
		if validateBoundedBoxExpression(Expression{Op: "bounded-read", Type: checked, Arguments: []Expression{receiver}}) == nil {
			t.Fatal("unsupported observation receiver accepted", receiver)
		}
	}
	ctor := Expression{Op: "bounded-new", Type: owner, Arguments: []Expression{{Op: "constant", Type: TypeI64, Value: "1"}}}
	base := Expression{Op: "bounded-read", Type: checked, Arguments: []Expression{ctor}}
	for _, change := range []func(*Expression){
		func(e *Expression) { e.Arguments = nil },
		func(e *Expression) { e.Arguments = append(e.Arguments, ctor) },
		func(e *Expression) { e.Type = TypeI64 },
		func(e *Expression) { e.TypeArguments = []Type{TypeI64} },
		func(e *Expression) { e.Name = "unexpected" },
	} {
		e := base
		change(&e)
		if validateBoundedBoxExpression(e) == nil {
			t.Fatal("malformed observation accepted", e)
		}
	}
	write := Expression{Op: "bounded-write", Type: TypeBool, Arguments: []Expression{ctor, {Op: "constant", Type: TypeI64, Value: "2"}}}
	if err := validateBoundedBoxExpression(write); err == nil || !strings.Contains(err.Error(), "requires a variable") {
		t.Fatal("temporary mutation accepted", err)
	}
}

func TestBoundedObservationsPreserveMoves(t *testing.T) {
	owner := BoundedBoxType(TypeI64)
	for _, mode := range []OwnershipMode{OwnershipValue, OwnershipBorrow, OwnershipBorrowMut} {
		for _, op := range []string{"bounded-has", "bounded-read"} {
			p, q := ownedVar("p", owner), ownedVar("q", owner)
			typ := TypeBool
			if op == "bounded-read" {
				typ = RecordType([]RecordField{{"ok", TypeBool}, {"value", TypeI64}})
			}
			e := Expression{Op: op, Type: typ, Arguments: []Expression{selectValue(effectBool(false), p, q)}}
			flow := ownershipFlow{types: map[string]Type{"p": owner, "q": owner}, modes: map[string]OwnershipMode{"p": mode}, moved: map[string]bool{}, readOnly: map[string]bool{}, references: map[string]referenceOrigins{}}
			err := validateOwnershipValue(e, &flow, map[string]Function{})
			if (err != nil) != (mode != OwnershipValue) {
				t.Fatal("selected borrowed owner observation", mode, op, err)
			}
			if mode == OwnershipValue && (!flow.moved["p"] || !flow.moved["q"]) {
				t.Fatal("selected temporary failed to join moved states", flow.moved)
			}
		}
	}
}

func TestBoundedObservationsOrderedCalls(t *testing.T) {
	owner := BoundedBoxType(TypeI64)
	makeHas := func(n string) Expression {
		return Expression{Op: "bounded-has", Type: TypeBool, Arguments: []Expression{{Op: "bounded-new", Type: owner, Arguments: []Expression{{Op: "constant", Type: TypeI64, Value: n}}}}}
	}
	e := ownedCall("pair", TypeBool, makeHas("1"), makeHas("2"))
	if !needsCPPCallArguments(e) {
		t.Fatal("pool observations need ordered call snapshots")
	}
	functions := map[string]Function{"pair": {Symbol: "pair", Result: TypeBool, Parameters: []Value{{Name: "a", Type: TypeBool}, {Name: "b", Type: TypeBool}}}}
	code, err := emitCPPExpression(e, nil, functions)
	if err != nil || strings.Count(code, ".has()") != 2 || !strings.Contains(code, "auto kir_ordered0 = ") || !strings.Contains(code, "auto kir_ordered1 = ") {
		t.Fatal("missing independent ordered snapshots", err, code)
	}
}

func TestBoundedObservationArraySnapshots(t *testing.T) {
	owner := BoundedBoxType(TypeI64)
	checked := RecordType([]RecordField{{"ok", TypeBool}, {"value", TypeI64}})
	ctor := Expression{Op: "bounded-new", Type: owner, Arguments: []Expression{{Op: "constant", Type: TypeI64, Value: "1"}}}
	read := Expression{Op: "bounded-read", Type: checked, Arguments: []Expression{ctor}}
	e := Expression{Op: "array-new", Type: ArrayType(2, checked), Arguments: []Expression{read, read}}
	code, err := emitCPPExpression(e, nil, nil)
	if err != nil || !strings.Contains(code, "kir_element_0 = ") || !strings.Contains(code, "kir_element_1 = ") || strings.Count(code, "kir_bounded_box<std::int64_t>(") != 2 {
		t.Fatal("array observations need separate value lifetimes", err, code)
	}
	if !strings.Contains(code, "std::move(kir_element_0)") || !strings.Contains(code, "std::move(kir_element_1)") {
		t.Fatal("array snapshots should move directly into final storage", code)
	}
	read.Arguments = []Expression{ownedVar("p", owner)}
	e.Arguments = []Expression{read, read}
	if hasTemporaryBoundedOwner(e) {
		t.Fatal("stable observations gained a temporary owner")
	}
	code, err = emitCPPExpression(e, map[string]string{"p": "p"}, nil)
	if err != nil || strings.Contains(code, "kir_element_") {
		t.Fatal("ordinary array construction unnecessarily staged", err, code)
	}
}
