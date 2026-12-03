package kir

import (
	"bytes"
	"testing"
)

func TestGenericCopyRecordsAndTransport(t *testing.T) {
	p := ParameterType("T")
	callback := FunctionType([]Type{p}, p)
	packet := RecordType([]RecordField{{"items", DynamicArrayType(p)}, {"run", callback}, {"value", p}})
	nested := RecordType([]RecordField{{"packet", packet}, {"pair", ArrayType(2, packet)}})
	for _, constraint := range []string{"any", "comparable", "ordered", "integer", "signedInteger", "unsignedInteger", "number", "floating"} {
		f := Function{Name: "CopyPacket", Symbol: "copy_packet", TypeParameters: []TypeParameter{{Name: "T", Constraint: constraint}}, Parameters: []Value{{Name: "value", Type: nested}}, Result: nested, Body: []Statement{ownedReturn(ownedVar("value", nested))}}
		m := testRecordModule()
		m.Memory = MemoryHosted
		m.Functions = append(m.Functions, f)
		data, _, err := Encode(m)
		if (err == nil) != (constraint != "any") {
			t.Fatal("record copy proof", constraint, err)
		}
		if err != nil {
			continue
		}
		decoded, err := Decode(data)
		if err != nil {
			t.Fatal(err)
		}
		again, _, err := Encode(decoded)
		if err != nil || !bytes.Equal(data, again) {
			t.Fatal("unstable copy record transport", err)
		}
		if _, err := EmitCPP(decoded); err != nil {
			t.Fatal(err)
		}
		if !genericCopyValueType(f, nested) || functionComparableValueType(f, nested) {
			t.Fatal("copy and comparison proofs conflated", constraint)
		}
		if !genericFunctionReferenceArgument(f, nested) {
			t.Fatal("scoped copy record specialization rejected", constraint)
		}
		eq := Expression{Op: "binary", Type: TypeBool, Operator: "==", Arguments: []Expression{ownedVar("a", nested), ownedVar("b", nested)}}
		if validBinaryForFunction(f, eq) || satisfiesTypeParameterConstraint(f, nested, "comparable") {
			t.Fatal("noncomparable fields enabled equality")
		}
		// Owning storage uses the copy proof independently of equality.
		if _, ok := DynamicArrayInfo(DynamicArrayType(packet)); !ok {
			t.Fatal("copyable record storage rejected")
		}
	}
	f := Function{TypeParameters: []TypeParameter{{Name: "T", Constraint: "comparable"}}}
	for _, bad := range []Type{ParameterType("Missing"), OwnedScalarType(TypeI64), ScalarRefType(TypeI64), SharedBoxType(TypeI64), WeakBoxType(TypeI64), ChannelType(TypeI64), TaskType(TypeI64), BoundedBoxType(TypeI64), MapType(TypeString, OwnedScalarType(TypeI64))} {
		for _, shape := range []Type{bad, ArrayType(0, bad), FunctionType([]Type{bad}, p)} {
			value := RecordType([]RecordField{{"value", p}, {"other", shape}})
			if genericCopyValueType(f, value) || genericFunctionReferenceArgument(f, value) {
				t.Fatal("record hides an unknown/capability leaf", value)
			}
			invalid := f
			invalid.Name, invalid.Symbol = "InvalidCopy", "invalid_copy"
			invalid.Parameters = []Value{{Name: "input", Type: value}}
			invalid.Result = value
			invalid.Body = []Statement{ownedReturn(ownedVar("input", value))}
			m := testRecordModule()
			m.Memory = MemoryHosted
			m.Functions = append(m.Functions, invalid)
			if _, _, err := Encode(m); err == nil {
				t.Fatal("invalid copy-record module serialized", value)
			}
		}
	}
}
