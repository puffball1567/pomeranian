package kir

import (
	"bytes"
	"testing"
)

func TestAggregateComparableConstraintsAndTransport(t *testing.T) {
	p, q := ParameterType("T"), ParameterType("U")
	for _, constraint := range []string{"any", "comparable", "ordered", "integer", "signedInteger", "unsignedInteger", "number", "floating"} {
		context := Function{TypeParameters: []TypeParameter{{Name: "T", Constraint: constraint}, {Name: "U", Constraint: "comparable"}}}
		record := RecordType([]RecordField{{"pair", ArrayType(2, p)}, {"value", p}, {"other", q}})
		for _, typ := range []Type{p, ArrayType(0, p), ArrayType(2, p), record, ArrayType(2, record), RecordType([]RecordField{{"inner", record}})} {
			want := constraint != "any"
			if got := satisfiesTypeParameterConstraint(context, typ, "comparable"); got != want {
				t.Fatal("aggregate proof", constraint, typ, got)
			}
		}
		v := ParameterType("V")
		same := Function{Name: "Same", Symbol: "same", TypeParameters: []TypeParameter{{Name: "V", Constraint: "comparable"}}, Parameters: []Value{{Name: "a", Type: v}, {Name: "b", Type: v}}, Result: TypeBool, Body: []Statement{ownedReturn(Expression{Op: "binary", Type: TypeBool, Operator: "==", Arguments: []Expression{ownedVar("a", v), ownedVar("b", v)}})}}
		cell := RecordType([]RecordField{{"value", p}})
		value := Expression{Op: "record-new", Type: cell, Fields: []string{"value"}, Arguments: []Expression{ownedVar("a", p)}}
		call := ownedCall(same.Symbol, TypeBool, value, value)
		call.TypeArguments = []Type{cell}
		forward := Function{Name: "Forward", Symbol: "forward", TypeParameters: []TypeParameter{{Name: "T", Constraint: constraint}}, Parameters: []Value{{Name: "a", Type: p}}, Result: TypeBool, Body: []Statement{ownedReturn(call)}}
		m := testRecordModule()
		m.Functions = append(m.Functions, same, forward)
		data, _, err := Encode(m)
		if (err == nil) != (constraint != "any") {
			t.Fatal("call proof", constraint, err)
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
			t.Fatal("unstable aggregate forwarding transport", err)
		}
		if _, err := EmitCPP(decoded); err != nil {
			t.Fatal(err)
		}
	}
	f := Function{TypeParameters: []TypeParameter{{Name: "T", Constraint: "comparable"}}}
	for _, bad := range []Type{q, OwnedScalarType(TypeI64), ScalarRefType(TypeI64), DynamicArrayType(p), FunctionType(nil, TypeI64)} {
		for _, typ := range []Type{bad, ArrayType(0, bad), RecordType([]RecordField{{"safe", p}, {"unsafe", bad}})} {
			if satisfiesTypeParameterConstraint(f, typ, "comparable") {
				t.Fatal("unproved leaf accepted", typ)
			}
		}
	}
}
