package kir

import (
	"strings"
	"testing"
)

func TestTupleSequenceContracts(t *testing.T) {
	tuple := RecordType([]RecordField{{"item_00", TypeI64}, {"item_01", TypeI64}})
	source := Expression{Op: "record-new", Type: tuple, Fields: []string{"item_00", "item_01"}, Arguments: []Expression{{Op: "constant", Type: TypeI64, Value: "20"}, {Op: "constant", Type: TypeI64, Value: "22"}}}
	for _, op := range []string{"tuple-length", "tuple-to-array"} {
		typ := TypeI64
		if op == "tuple-to-array" {
			typ = ArrayType(2, TypeI64)
		}
		e := Expression{Op: op, Type: typ, Arguments: []Expression{source}}
		m := testRecordModule()
		zero := Expression{Op: "constant", Type: TypeI64, Value: "0"}
		m.Functions[0].Body = []Statement{{Op: "discard", Value: &e}, ownedReturn(zero)}
		code, err := EmitCPP(m)
		if err != nil || !strings.Contains(string(code), "kir_tuple") {
			t.Fatal(op, err)
		}
		if _, err := EmitGo(m, "example"); err == nil {
			t.Fatal("unsupported backend accepted tuple sequence", op)
		}
		for _, change := range []func(*Expression){
			func(v *Expression) { v.Arguments = nil }, func(v *Expression) { v.Arguments = append(v.Arguments, source) },
			func(v *Expression) { v.Name = "extra" }, func(v *Expression) { v.Target = "extra" }, func(v *Expression) { v.Operator = "extra" },
			func(v *Expression) { v.Value = "extra" }, func(v *Expression) { v.Intrinsic = "extra" }, func(v *Expression) { v.Fields = []string{"item_00"} }, func(v *Expression) { v.TypeArguments = []Type{TypeI64} },
			func(v *Expression) { v.Type = TypeBool }, func(v *Expression) { v.Arguments[0].Type = ArrayType(2, TypeI64) },
			func(v *Expression) { v.Arguments[0].Type = RecordType([]RecordField{{"named", TypeI64}}) },
		} {
			bad := e
			bad.Arguments = append([]Expression(nil), e.Arguments...)
			change(&bad)
			if validateTupleSequence(Function{}, bad) == nil {
				t.Fatal("malformed tuple sequence accepted", bad)
			}
		}
		direct := emitCPPTupleSequence(e, []string{"Make()"})
		if strings.Count(direct, "Make()") != 1 {
			t.Fatal("tuple receiver duplicated", direct)
		}
	}
	empty := Expression{Op: "record-new", Type: RecordType(nil)}
	for _, e := range []Expression{
		{Op: "tuple-length", Type: TypeI64, Arguments: []Expression{empty}},
		{Op: "tuple-to-array", Type: ArrayType(0, TypeString), Arguments: []Expression{empty}},
	} {
		if err := validateTupleSequence(Function{}, e); err != nil {
			t.Fatal(err)
		}
	}
	heterogeneous := RecordType([]RecordField{{"item_00", TypeI64}, {"item_01", TypeBool}})
	e := Expression{Op: "tuple-to-array", Type: ArrayType(2, TypeI64), Arguments: []Expression{ownedVar("input", heterogeneous)}}
	if validateTupleSequence(Function{}, e) == nil {
		t.Fatal("heterogeneous tuple conversion accepted")
	}
	owner := RecordType([]RecordField{{"item_00", OwnedScalarType(TypeI64)}})
	e = Expression{Op: "tuple-length", Type: TypeI64, Arguments: []Expression{ownedVar("input", owner)}}
	if err := validateTupleSequence(Function{}, e); err != nil {
		t.Fatal("noncopying owner observation rejected", err)
	}
	m := testRecordModule()
	m.Memory = MemoryHosted
	m.Functions = append(m.Functions, Function{Name: "Size", Symbol: "tuple_size", Parameters: []Value{{Name: "input", Type: owner}}, Result: TypeI64, Body: []Statement{ownedReturn(e)}})
	inferred := InferOwnership(m)
	if inferred.Functions[len(inferred.Functions)-1].Parameters[0].Ownership != OwnershipBorrow {
		t.Fatal("tuple length consumed an owner")
	}
	if _, err := EmitCPP(inferred); err != nil {
		t.Fatal("owner tuple length emission", err)
	}
	e.Op = "tuple-to-array"
	e.Type = ArrayType(1, OwnedScalarType(TypeI64))
	if validateTupleSequence(Function{}, e) == nil {
		t.Fatal("owner copy accepted")
	}
	parameter := Type("parameter:T")
	generic := RecordType([]RecordField{{"item_00", parameter}})
	e = Expression{Op: "tuple-to-array", Type: ArrayType(1, parameter), Arguments: []Expression{ownedVar("input", generic)}}
	f := Function{TypeParameters: []TypeParameter{{Name: "T", Constraint: "comparable"}}}
	if err := validateTupleSequence(f, e); err != nil {
		t.Fatal(err)
	}
	f.TypeParameters[0].Constraint = ""
	if validateTupleSequence(f, e) == nil {
		t.Fatal("unproved generic copy accepted")
	}
}
