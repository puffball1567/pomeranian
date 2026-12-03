package kir

import (
	"bytes"
	"strings"
	"testing"
)

func nativeScalarModule(t Type) Module {
	m := nativeObjectModule()
	m.Functions[0].Parameters = []Value{{Name: "value", Type: t}}
	m.Functions[0].ForeignCPP.ParameterPassing = []string{"const-ref"}
	m.Functions[1].Result = t
	m.Functions[2].Parameters[1].Type = t
	m.Functions[2].ForeignCPP.ParameterPassing = []string{"receiver", "const-ref"}
	m.Functions[4].Body = []Statement{ownedReturn(Expression{Op: "constant", Type: TypeI64, Value: "0"})}
	return m
}

func TestNativeObjectScalarReferences(t *testing.T) {
	for _, typ := range []Type{TypeBool, TypeI8, TypeI16, TypeI32, TypeI64, TypeU8, TypeU16, TypeU32, TypeU64, TypeF32, TypeF64} {
		m := nativeScalarModule(typ)
		data, _, err := Encode(m)
		if err != nil {
			t.Fatal(typ, err)
		}
		n, err := Decode(data)
		if err != nil {
			t.Fatal(err)
		}
		again, _, err := Encode(n)
		if err != nil || !bytes.Equal(data, again) {
			t.Fatal("native scalar transport", typ, err)
		}
		cpp, err := EmitCPP(n)
		if err != nil {
			t.Fatal(err)
		}
		if !strings.Contains(string(cpp), "static_cast<const "+cppType(typ)+"&>(p0)") || !strings.Contains(string(cpp), "const "+cppType(typ)+"&) noexcept") {
			t.Fatal("native snapshot reference missing", typ)
		}
		if (typ == TypeF32 || typ == TypeF64) && !strings.Contains(string(cpp), "floating-point semantics do not permit") {
			t.Fatal("unused native floating signature lost IEEE profile")
		}
		for _, f := range InferOwnership(n).Functions {
			if f.ForeignCPP != nil && f.ForeignCPP.ObjectOperation == "method" && f.Parameters[0].Ownership != OwnershipBorrowMut {
				t.Fatal("reference modes weakened receiver exclusivity")
			}
		}
	}
}

func TestNativeObjectPassingRejections(t *testing.T) {
	for _, bad := range [][]string{{"value", "const-ref"}, {"receiver"}, {"receiver", "ref"}, {"receiver", "const-ref", "value"}} {
		m := nativeScalarModule(TypeF64)
		m.Functions[2].ForeignCPP.ParameterPassing = bad
		if err := Validate(m); err == nil {
			t.Fatal("invalid native passing profile accepted", bad)
		}
	}
	for _, bad := range []Type{TypeString, TypeC64, ArrayType(4097, TypeString), ScalarRefType(TypeF64), OwnedScalarType(TypeF64)} {
		m := nativeScalarModule(bad)
		if err := Validate(m); err == nil {
			t.Fatal("owning or unsupported native snapshot admitted", bad)
		}
	}
	m := nativeScalarModule(TypeF64)
	m.Functions[0].ForeignCPP.NoEscape = false
	if err := Validate(m); err == nil {
		t.Fatal("escaping constructor reference admitted")
	}
}
