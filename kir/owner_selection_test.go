package kir

import (
	"bytes"
	"strings"
	"testing"
)

func TestOwnerSelectionJoins(t *testing.T) {
	for _, typ := range []Type{NativeObjectType("native.hpp", "Native"), OwnedScalarType(TypeI64), BoundedBoxType(TypeI64), RecordType([]RecordField{{"owner", OwnedScalarType(TypeI64)}, {"tag", TypeI64}})} {
		a, b := ownedVar("a", typ), ownedVar("b", typ)
		for _, tc := range []struct {
			name                           string
			left, right                    Expression
			mode                           OwnershipMode
			observed, alreadyMoved, reject bool
		}{
			{"distinct alternatives", a, b, OwnershipValue, false, false, false},
			{"same alternative", a, a, OwnershipValue, false, false, false},
			{"nested alternatives", selectValue(effectBool(false), a, b), a, OwnershipValue, false, false, false},
			{"borrowed input", a, b, OwnershipBorrow, false, false, true},
			{"mutable borrowed input", a, b, OwnershipBorrowMut, false, false, true},
			{"live view", a, b, OwnershipValue, true, false, true},
			{"moved input", a, b, OwnershipValue, false, true, true},
		} {
			t.Run(string(typ)+"/"+tc.name, func(t *testing.T) {
				flow := ownershipFlow{types: map[string]Type{"a": typ, "b": typ}, modes: map[string]OwnershipMode{"a": tc.mode, "b": OwnershipValue}, moved: map[string]bool{"a": tc.alreadyMoved}, readOnly: map[string]bool{"a": true}, references: map[string]referenceOrigins{}}
				if tc.observed {
					flow.references["view"] = referenceOrigins{"a"}
				}
				e := selectValue(effectBool(true), tc.left, tc.right)
				if err := validateSelect(e); err != nil {
					t.Fatal("owner shape", err)
				}
				err := validateOwnershipValue(e, &flow, map[string]Function{})
				if (err != nil) != tc.reject {
					t.Fatal("selection ownership", err)
				}
				if !tc.reject {
					if !flow.moved["a"] {
						t.Fatal("selected source not moved")
					}
					wantB := tc.name != "same alternative"
					if flow.moved["b"] != wantB {
						t.Fatal("possible alternative not joined", flow.moved)
					}
				}
			})
		}
	}
}

func TestOwnerSelectionConstructorsAndTransport(t *testing.T) {
	for _, element := range []Type{TypeBool, TypeI8, TypeI16, TypeI32, TypeI64, TypeU8, TypeU16, TypeU32, TypeU64} {
		typ := OwnedScalarType(element)
		value := Expression{Op: "constant", Type: element, Value: "1"}
		if element == TypeBool {
			value.Value = "true"
		}
		allocation := Expression{Op: "owned-new", Type: typ, Arguments: []Expression{value}}
		choice := selectValue(effectBool(false), allocation, allocation)
		if validateSelect(choice) != nil {
			t.Fatal("constructor selection", element)
		}
		read := Expression{Op: "owned-read", Type: element, Arguments: []Expression{ownedVar("p", typ)}}
		m := Module{Version: Version, Name: "owner_selection", Memory: MemoryHosted, Entry: "entry", Functions: []Function{{Name: "Entry", Symbol: "entry", ExportC: true, Result: element, Body: []Statement{ownedDeclare("p", choice), ownedReturn(read)}}}}
		data, _, err := Encode(m)
		if err != nil {
			t.Fatal(err)
		}
		decoded, err := Decode(data)
		if err != nil {
			t.Fatal(err)
		}
		again, _, err := Encode(decoded)
		if err != nil || !bytes.Equal(data, again) {
			t.Fatal("unstable selection transport", err)
		}
		cpp, err := EmitCPP(decoded)
		if err != nil || !strings.Contains(string(cpp), "if (false)") {
			t.Fatal("structured constructor selection", err)
		}
	}
	owner := OwnedScalarType(TypeI64)
	a, b := ownedVar("a", owner), ownedVar("b", owner)
	f := Function{Name: "Choose", Symbol: "choose", Parameters: []Value{{Name: "a", Type: owner}, {Name: "b", Type: owner}}, Result: owner, Body: []Statement{ownedReturn(selectValue(effectBool(true), a, b))}}
	m := smallOwnedModule()
	m.Functions = append(m.Functions, f)
	inferred := InferOwnership(m)
	for _, p := range inferred.Functions[len(inferred.Functions)-1].Parameters {
		if p.Ownership != OwnershipConsume {
			t.Fatal("selection did not infer consumption", p)
		}
	}
	if err := Validate(m); err != nil {
		t.Fatal(err)
	}
	code := emitSelect(selectValue(effectBool(true), a, b), []string{"flag()", "Left()", "Right()"}, true)
	if strings.Count(code, "flag()") != 1 || strings.Count(code, "Left()") != 1 || strings.Count(code, "Right()") != 1 || !strings.Contains(code, "std::move(Left())") || !strings.Contains(code, "else { return std::move(Right())") {
		t.Fatal(code)
	}
	bad := f
	bad.Body = []Statement{ownedReturn(Expression{Op: "select", Type: owner})}
	m.Functions[len(m.Functions)-1] = bad
	if Validate(m) == nil {
		t.Fatal("malformed owner selection admitted")
	}
}

func TestOwnerSelectionBoundaries(t *testing.T) {
	owner := OwnedScalarType(TypeI64)
	for _, branch := range []Expression{
		{Op: "record-field", Name: "owner", Type: owner},
		{Op: "variable", Name: "p", Type: SharedBoxType(TypeI64)},
		{Op: "variable", Name: "p", Type: ScalarRefType(TypeI64)},
		{Op: "intrinsic", Intrinsic: CPPMoveIntrinsic, Type: owner},
	} {
		if ownerSelectionBranch(branch) {
			t.Fatal("unsupported owner branch admitted", branch)
		}
	}
	if ownerSelectionBranch(Expression{Op: "owned-new", Type: owner}) {
		t.Fatal("empty constructor admitted")
	}
}

func TestOwnerSelectionRecordStaging(t *testing.T) {
	o := OwnedScalarType(TypeI64)
	typ := RecordType([]RecordField{{"owner", o}, {"extra", o}, {"tag", TypeI64}})
	e := Expression{Op: "record-new", Type: typ, Fields: []string{"owner", "extra", "tag"}, Arguments: []Expression{ownedVar("left", o), ownedVar("right", o), {Op: "call", Type: TypeI64}}}
	code := emitCPPOwnedRecord(e, []string{"left", "right", "Tag()"})
	if !strings.Contains(code, "auto& kir_field_0 = left;") || !strings.Contains(code, "auto& kir_field_1 = right;") || strings.Count(code, "Tag()") != 1 || strings.Contains(code, "std::move(left)") || !strings.Contains(code, "std::move(kir_field_0)") {
		t.Fatal(code)
	}
	if strings.Index(code, "= left;") > strings.Index(code, "= right;") || strings.Index(code, "= right;") > strings.Index(code, "Tag()") {
		t.Fatal("field snapshots changed source order", code)
	}
}
