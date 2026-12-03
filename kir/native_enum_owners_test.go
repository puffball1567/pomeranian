package kir

import (
	"bytes"
	"strings"
	"testing"
)

func enumOwnerModule(base Type) Module {
	e := NativeEnumType("enums.hpp", "api::Mode", base)
	box := OwnedScalarType(e)
	m := Module{Version: Version, Name: "enum_owners", Memory: MemoryHosted, Entry: "entry"}
	m.Functions = []Function{
		{Name: "Make", Symbol: "make", Result: box, Parameters: []Value{{Name: "v", Type: e}}, Body: []Statement{ownedReturn(ownedNew(ownedVar("v", e)))}},
		{Name: "Peek", Symbol: "peek", Result: e, Parameters: []Value{{Name: "p", Type: box}}, Body: []Statement{ownedReturn(ownedRead(ownedVar("p", box)))}},
		{Name: "Write", Symbol: "write", Result: TypeVoid, Parameters: []Value{{Name: "p", Type: box}, {Name: "v", Type: e}}, Body: []Statement{ownedDiscard(ownedWrite(ownedVar("p", box), ownedVar("v", e)))}},
		{Name: "Move", Symbol: "move", Result: box, Parameters: []Value{{Name: "p", Type: box}}, Body: []Statement{ownedReturn(ownedVar("p", box))}},
		{Name: "Entry", Symbol: "entry", ExportC: true, Result: TypeI64, Body: []Statement{ownedReturn(Expression{Op: "constant", Type: TypeI64, Value: "42"})}},
	}
	return m
}
func TestNativeEnumOwnerContracts(t *testing.T) {
	for _, base := range []Type{TypeI8, TypeI16, TypeI32, TypeI64, TypeU8, TypeU16, TypeU32, TypeU64} {
		m := enumOwnerModule(base)
		e := m.Functions[0].Parameters[0].Type
		box := OwnedScalarType(e)
		ref := ScalarRefType(e)
		array := DynamicArrayType(box)
		if !isOwnedScalar(box) || !isOwnedArray(array) || !isScalarRef(ref) || genericCopyValueType(Function{}, box) || genericCopyValueType(Function{}, array) {
			t.Fatal("enum owner classifications", base)
		}
		for _, bad := range []Type{OwnedScalarType(box), ScalarRefType(box), SharedBoxType(box), BoundedBoxType(box), DynamicArrayType(ref)} {
			if validFunctionType(bad, nil) {
				t.Fatal("unmodeled capability admitted", bad)
			}
		}
		data, _, err := Encode(m)
		if err != nil {
			t.Fatal(err)
		}
		n, err := Decode(data)
		if err != nil {
			t.Fatal(err)
		}
		again, _, err := Encode(n)
		if err != nil || !bytes.Equal(data, again) {
			t.Fatal("enum owner transport", err)
		}
		cpp, err := EmitCPP(n)
		if err != nil || !strings.Contains(string(cpp), "#include \"enums.hpp\"") || !strings.Contains(string(cpp), "std::underlying_type_t<api::Mode>") {
			t.Fatal("owner signature lost enum profile", err)
		}
		modes := InferOwnership(m).Functions
		if modes[1].Parameters[0].Ownership != OwnershipBorrow || modes[2].Parameters[0].Ownership != OwnershipBorrowMut || modes[3].Parameters[0].Ownership != OwnershipConsume {
			t.Fatal("incorrect owner modes", base)
		}
		bad := enumOwnerModule(base)
		bad.Memory = ""
		if Validate(bad) == nil {
			t.Fatal("hosted memory bypass")
		}
		bad = enumOwnerModule(base)
		bad.Functions[0].ExportC = true
		if Validate(bad) == nil {
			t.Fatal("owner entered C ABI")
		}
		other := NativeEnumType("enums.hpp", "api::Other", base)
		if validateOwnedWrite(ownedWrite(ownedVar("p", box), ownedVar("v", other))) == nil {
			t.Fatal("enum identity erased on write")
		}
		if _, err = EmitGo(m, "generated"); err == nil {
			t.Fatal("native enum owner exposed to retained Go")
		}
	}
}
func TestNativeEnumOwnerHeaderUsage(t *testing.T) {
	e := NativeEnumType("enums.hpp", "api::Mode", TypeU8)
	for _, typ := range []Type{OwnedScalarType(e), ScalarRefType(e), DynamicArrayType(OwnedScalarType(e))} {
		m := enumOwnerModule(TypeU8)
		m.Functions[0] = Function{Name: "Unused", Symbol: "unused", Result: TypeI64, Parameters: []Value{{Name: "v", Type: typ}}, Body: []Statement{ownedReturn(Expression{Op: "constant", Type: TypeI64, Value: "0"})}}
		m.Functions = []Function{m.Functions[0], m.Functions[len(m.Functions)-1]}
		cpp, err := EmitCPP(m)
		if err != nil || !strings.Contains(string(cpp), "std::underlying_type_t<api::Mode>") {
			t.Fatal("unused capability lost enum metadata", typ, err)
		}
	}
}
