package kir

import (
	"bytes"
	"strings"
	"testing"
)

func TestDeferredValueSnapshots(t *testing.T) {
	for _, typ := range []Type{TypeI8, TypeU64, TypeBool, TypeF32, TypeF64, TypeString, TypeC64, TypeC128, FunctionType([]Type{TypeC64}, TypeC128), ArrayType(2, TypeC64),
		ArrayType(2, TypeString), DynamicArrayType(TypeF64),
		RecordType([]RecordField{{"head", TypeString}, {"tail", ArrayType(2, TypeF32)}})} {
		m := deferredTestModule()
		m.Memory = MemoryHosted
		m.Functions[0].Parameters[0].Type = typ
		call := Expression{Op: "call", Target: "cleanup", Type: TypeVoid, Arguments: []Expression{{Op: "variable", Type: typ, Name: "value"}}}
		m.Functions = append(m.Functions, Function{Name: "Schedule", Symbol: "schedule", Parameters: []Value{{Name: "value", Type: typ}}, Result: TypeVoid,
			Body: []Statement{{Op: "defer", Value: &call}, {Op: "return"}}})
		m.Functions[1].Body = m.Functions[1].Body[1:]
		data, _, err := Encode(m)
		if err != nil {
			t.Fatal(typ, err)
		}
		decoded, err := Decode(data)
		if err != nil {
			t.Fatal(err)
		}
		again, _, err := Encode(decoded)
		if err != nil || !bytes.Equal(data, again) {
			t.Fatal("snapshot transport changed", typ, err)
		}
		cpp, err := EmitCPP(decoded)
		if err != nil || !strings.Contains(string(cpp), "std::move(kir_snapshot_0)") {
			t.Fatal("snapshot not moved into its guard", typ, err)
		}
	}
}

func TestDeferredSnapshotCapabilities(t *testing.T) {
	for _, typ := range []Type{TypeVoid, TypeConstInt, ScalarRefType(TypeI64), Type("owned:i64"),
		RecordType([]RecordField{{"owner", Type("owned:i64")}}),
		ArrayType(2, ScalarRefType(TypeI64)), DynamicArrayType(Type("owned:i64")), Type("parameter:T")} {
		if deferredSnapshotType(typ, 0) {
			t.Fatal("capability/unresolved snapshot accepted", typ)
		}
	}
	if deferredSnapshotType(TypeString, 33) {
		t.Fatal("depth budget ignored")
	}
}
