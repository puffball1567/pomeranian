package kir

import (
	"strings"
	"testing"
)

func TestTupleTransformContracts(t *testing.T) {
	tuple := RecordType([]RecordField{{"item_00", TypeI64}, {"item_01", TypeBool}})
	source := Expression{Op: "record-new", Type: tuple, Fields: []string{"item_00", "item_01"}, Arguments: []Expression{{Op: "constant", Type: TypeI64, Value: "42"}, effectBool(true)}}
	index := func(n string) Expression { return Expression{Op: "constant", Type: TypeI64, Value: n} }
	cases := []Expression{
		{Op: "tuple-slice", Type: RecordType([]RecordField{{"item_00", TypeBool}}), Arguments: []Expression{source, index("1"), index("2")}},
		{Op: "tuple-reversed", Type: RecordType([]RecordField{{"item_00", TypeBool}, {"item_01", TypeI64}}), Arguments: []Expression{source}},
		{Op: "tuple-with", Type: tuple, Arguments: []Expression{source, index("1"), effectBool(false)}},
	}
	for _, e := range cases {
		if err := validateTupleTransform(Function{}, e); err != nil {
			t.Fatal(e.Op, err)
		}
		m := testRecordModule()
		zero := index("0")
		m.Functions[0].Body = []Statement{{Op: "discard", Value: &e}, ownedReturn(zero)}
		if _, err := EmitCPP(m); err != nil {
			t.Fatal(e.Op, err)
		}
		if _, err := EmitGo(m, "example"); err == nil {
			t.Fatal("unsupported backend accepted tuple transform")
		}
		arguments := []string{"Input()", "1", "Replacement()"}
		code := emitCPPTupleTransform(e, arguments)
		if strings.Count(code, "Input()") != 1 {
			t.Fatal("receiver duplicated", code)
		}
		if e.Op == "tuple-with" && (strings.Count(code, "Replacement()") != 1 || strings.Index(code, "Input()") > strings.Index(code, "Replacement()")) {
			t.Fatal("replacement staging", code)
		}
		if needsCPPSequencing(e, map[string]bool{}) {
			t.Fatal("tuple transform staging duplicated")
		}
		for _, change := range []func(*Expression){
			func(v *Expression) { v.Arguments = nil }, func(v *Expression) { v.Arguments = append(v.Arguments, index("0")) },
			func(v *Expression) { v.Name = "extra" }, func(v *Expression) { v.Target = "extra" }, func(v *Expression) { v.Value = "extra" }, func(v *Expression) { v.Operator = "extra" }, func(v *Expression) { v.Intrinsic = "extra" }, func(v *Expression) { v.Fields = []string{"item_00"} }, func(v *Expression) { v.TypeArguments = []Type{TypeI64} },
			func(v *Expression) { v.Type = TypeBool }, func(v *Expression) { v.Arguments[0].Type = ArrayType(2, TypeI64) },
			func(v *Expression) { v.Arguments[0].Type = RecordType([]RecordField{{"named", TypeI64}}) },
		} {
			bad := e
			bad.Arguments = append([]Expression(nil), e.Arguments...)
			change(&bad)
			if validateTupleTransform(Function{}, bad) == nil {
				t.Fatal("malformed tuple transform accepted", bad)
			}
		}
	}
	for _, args := range [][]Expression{{source, index("-1"), index("2")}, {source, index("2"), index("1")}, {source, index("0"), index("3")}, {source, ownedVar("position", TypeI64), index("2")}} {
		if validateTupleTransform(Function{}, Expression{Op: "tuple-slice", Type: tuple, Arguments: args}) == nil {
			t.Fatal("invalid tuple slice bounds accepted")
		}
	}
	bad := cases[2]
	bad.Arguments = []Expression{source, index("2"), effectBool(true)}
	if validateTupleTransform(Function{}, bad) == nil {
		t.Fatal("out-of-range replacement accepted")
	}
	bad.Arguments = []Expression{source, index("1"), index("0")}
	if validateTupleTransform(Function{}, bad) == nil {
		t.Fatal("wrong replacement type accepted")
	}
	empty := Expression{Op: "record-new", Type: RecordType(nil)}
	for _, e := range []Expression{{Op: "tuple-slice", Type: empty.Type, Arguments: []Expression{source, index("2"), index("2")}}, {Op: "tuple-reversed", Type: empty.Type, Arguments: []Expression{empty}}} {
		if err := validateTupleTransform(Function{}, e); err != nil {
			t.Fatal(err)
		}
	}
	parameter := Type("parameter:T")
	generic := RecordType([]RecordField{{"item_00", parameter}})
	e := Expression{Op: "tuple-reversed", Type: generic, Arguments: []Expression{ownedVar("input", generic)}}
	f := Function{TypeParameters: []TypeParameter{{Name: "T", Constraint: "comparable"}}}
	if err := validateTupleTransform(f, e); err != nil {
		t.Fatal(err)
	}
	f.TypeParameters[0].Constraint = ""
	if validateTupleTransform(f, e) == nil {
		t.Fatal("unproved generic tuple copy accepted")
	}
	owner := RecordType([]RecordField{{"item_00", OwnedScalarType(TypeI64)}})
	e = Expression{Op: "tuple-slice", Type: empty.Type, Arguments: []Expression{ownedVar("input", owner), index("0"), index("0")}}
	if validateTupleTransform(Function{}, e) == nil {
		t.Fatal("empty result bypassed owner copy policy")
	}
}
