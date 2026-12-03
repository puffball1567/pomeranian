package kir

import (
	"bytes"
	"strings"
	"testing"
)

func genericSnapshotModule() Module {
	m := snapshotCallModule()
	f := &m.Functions[4]
	f.TypeParameters = []TypeParameter{{Name: "T", Constraint: "any"}}
	f.Parameters = append(f.Parameters, Value{Name: "value", Type: ParameterType("T")})
	f.Result = ParameterType("T")
	f.Body = append(f.Body, ownedReturn(ownedVar("value", ParameterType("T"))))
	e := m.Functions[2].Body[1].Value
	e.Type, e.TypeArguments = TypeU32, []Type{TypeU32}
	e.Arguments = append(e.Arguments, effectConstant(42))
	return m
}

func TestGenericSnapshotTransport(t *testing.T) {
	for _, fresh := range []bool{false, true} {
		m := genericSnapshotModule()
		if fresh {
			m.Functions[2].Body[1].Value.Arguments[0] = *m.Functions[2].Body[0].Value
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
			t.Fatal("generic snapshot transport", err)
		}
		f := n.Functions[4]
		if !f.Parameters[0].NoConsume || f.Parameters[0].Ownership != OwnershipBorrowMut || f.Parameters[2].Ownership != OwnershipBorrow {
			t.Fatal("generic body lost its inferred contracts", f.Parameters)
		}
		cpp, err := EmitCPP(n)
		if err != nil || !strings.Contains(string(cpp), "set<std::uint32_t>(kir_receiver") {
			t.Fatal("missing closed native template call", err)
		}
	}
}

func TestGenericSnapshotCopyModes(t *testing.T) {
	receiver := RecordType([]RecordField{{"owner", OwnedScalarType(TypeI64)}})
	for _, typ := range []Type{TypeBool, TypeI8, TypeI16, TypeI32, TypeI64, TypeU8, TypeU16, TypeU32, TypeU64, TypeF32, TypeF64, TypeC64, TypeC128, TypeString, ArrayType(2, TypeI64), DynamicArrayType(TypeString), MapType(TypeString, TypeI64), RecordType([]RecordField{{"field", TypeString}}), FunctionType([]Type{TypeI64}, TypeI64)} {
		for _, mode := range []OwnershipMode{OwnershipBorrow, OwnershipConsume} {
			f := Function{Symbol: "use", TypeParameters: []TypeParameter{{Name: "T", Constraint: "any"}}, Parameters: []Value{{Name: "self", Type: receiver, NoConsume: true, Ownership: OwnershipBorrowMut}, {Name: "value", Type: ParameterType("T"), Ownership: mode}}, Result: ParameterType("T")}
			e := ownedCall("use", typ, ownedVar("self", receiver), ownedCall("make", typ))
			e.TypeArguments, e.SnapshotArguments = []Type{typ}, true
			fs := map[string]Function{"use": f, "make": {Symbol: "make", Result: typ}}
			if !snapshotOwnerCall(e, fs) {
				t.Fatal("closed value mode rejected", typ, mode)
			}
			cpp, err := emitCPPExpressionWithEffects(e, map[string]string{"self": "self"}, fs, map[string]bool{})
			if err != nil || !strings.Contains(cpp, "use<"+cppType(typ)+">") {
				t.Fatal("closed snapshot template emission", typ, mode, err)
			}
		}
	}
}

func TestGenericSnapshotBoundaries(t *testing.T) {
	m := InferOwnership(genericSnapshotModule())
	f := m.Functions[4]
	e := *m.Functions[2].Body[1].Value
	for _, typ := range []Type{ParameterType("Outer"), ArrayType(0, ParameterType("Outer")), OwnedScalarType(TypeU32), ScalarRefType(TypeU32), BoundedBoxType(TypeU32), NativeObjectType("native.hpp", "Native"), TaskType(TypeU32), SharedBoxType(TypeU32), ChannelType(TypeU32), RecordType([]RecordField{{"owner", OwnedScalarType(TypeU32)}}), FunctionType([]Type{OwnedScalarType(TypeU32)}, TypeU32)} {
		call := e
		call.TypeArguments = []Type{typ}
		if snapshotOwnerCall(call, map[string]Function{"set": f}) {
			t.Fatal("symbolic or resource specialization admitted", typ)
		}
	}
	f.Parameters[2].Ownership = OwnershipBorrowMut
	if snapshotOwnerCall(e, map[string]Function{"set": f}) {
		t.Fatal("exclusive generic reference cannot bind to a value snapshot")
	}
	m = genericSnapshotModule()
	m.Functions[2].Body[0].ReadOnly = true
	if err := Validate(m); err == nil || !strings.Contains(err.Error(), "read-only local") {
		t.Fatal("generic snapshots must retain named receiver constness", err)
	}
}
