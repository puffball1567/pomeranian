package kir

import (
	"bytes"
	"strings"
	"testing"
)

func TestFloatingOwnersPayloadsAndTransport(t *testing.T) {
	for _, typ := range []Type{TypeF32, TypeF64} {
		box, pool, ref, shared, weak := OwnedScalarType(typ), BoundedBoxType(typ), ScalarRefType(typ), SharedBoxType(typ), WeakBoxType(typ)
		for _, handle := range []Type{box, pool, ref, shared, weak} {
			if !typeUsesFloating(handle) {
				t.Fatal("payload profile lost", handle)
			}
		}
		if !isOwnedScalar(box) || !isBoundedBox(pool) || !isScalarRef(ref) || !isSharedHandle(shared) || !isSharedHandle(weak) {
			t.Fatal("floating handle classification", typ)
		}
		bits := TypeU64
		value := "9223372036854775808"
		if typ == TypeF32 {
			bits, value = TypeU32, "2147483648"
		}
		input := Expression{Op: "bit-cast", Type: typ, Arguments: []Expression{{Op: "constant", Type: bits, Value: value}}}
		m := Module{Version: Version, Name: "floating_owners", Memory: MemoryHosted, Entry: "entry", BoxSlots: new(uint32), Functions: []Function{{Name: "entry", Symbol: "entry", ExportC: true, Result: typ, Body: []Statement{ownedDeclare("p", ownedNew(input)), ownedReturn(ownedRead(ownedVar("p", box)))}}}}
		data, _, err := Encode(m)
		if err != nil {
			t.Fatal(typ, err)
		}
		m, err = Decode(data)
		if err != nil {
			t.Fatal(err)
		}
		again, _, err := Encode(m)
		if err != nil || !bytes.Equal(data, again) {
			t.Fatal("floating owner transport", err)
		}
		cpp, err := EmitCPP(m)
		if err != nil {
			t.Fatal(err)
		}
		if !strings.Contains(string(cpp), "KIR requires IEEE binary32/binary64") {
			t.Fatal("floating profile omitted")
		}
		for _, handle := range []Type{pool, ref, shared, weak} {
			f := Function{Name: "Unused", Symbol: "unused", Result: TypeVoid, Parameters: []Value{{Name: "handle", Type: handle}}, Body: []Statement{{Op: "return"}}}
			if handle == ref {
				f.Parameters[0].Ownership = OwnershipBorrow
			}
			m.Functions = append(m.Functions[:1], f)
			if !moduleUsesFloating(m) {
				t.Fatal("signature payload not detected", handle)
			}
		}
	}
	for _, tpe := range []Type{TypeString, TypeC64, TypeC128, ParameterType("T"), ArrayType(2, TypeF32), "f064"} {
		if managedScalarPayload(tpe) {
			t.Fatal("unsupported managed payload", tpe)
		}
	}
}
func TestFloatingOwnersSignatureOnlyProfile(t *testing.T) {
	for _, handle := range []Type{OwnedScalarType(TypeF64), BoundedBoxType(TypeF32), ScalarRefType(TypeF64), SharedBoxType(TypeF32), WeakBoxType(TypeF64)} {
		m := Module{Version: Version, Name: "float_signature", Memory: MemoryHosted, Entry: "entry", BoxSlots: new(uint32), Functions: []Function{{Name: "Unused", Symbol: "unused", Parameters: []Value{{Name: "p", Type: handle}}, Result: TypeVoid, Body: []Statement{{Op: "return"}}}, {Name: "entry", Symbol: "entry", ExportC: true, Result: TypeI64, Body: []Statement{ownedReturn(Expression{Op: "constant", Type: TypeI64, Value: "0"})}}}}
		if !moduleUsesFloating(m) {
			t.Fatal("unused signature bypassed profile", handle)
		}
		cpp, err := EmitCPP(m)
		if err != nil {
			t.Fatal(handle, err)
		}
		if !strings.Contains(string(cpp), "floating-point semantics do not permit fast/finite-only math") {
			t.Fatal("signature lacks floating profile", handle)
		}
	}
}
