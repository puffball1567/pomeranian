package kir

import (
	"strings"
	"testing"
)

func TestTupleConcatContract(t *testing.T) {
	pair := RecordType([]RecordField{{"item_00", TypeI64}, {"item_01", TypeBool}})
	left := Expression{Op: "record-new", Type: RecordType([]RecordField{{"item_00", TypeI64}}), Fields: []string{"item_00"}, Arguments: []Expression{{Op: "constant", Type: TypeI64, Value: "42"}}}
	right := Expression{Op: "array-new", Type: ArrayType(1, TypeBool), Arguments: []Expression{effectBool(true)}}
	e := Expression{Op: "tuple-concat", Type: pair, Arguments: []Expression{left, right}}
	m := testRecordModule()
	zero := Expression{Op: "constant", Type: TypeI64, Value: "0"}
	m.Functions[0].Body = []Statement{{Op: "discard", Value: &e}, ownedReturn(zero)}
	cpp, err := EmitCPP(m)
	if err != nil || !strings.Contains(string(cpp), "kir_tuple_0.F0") || !strings.Contains(string(cpp), "kir_tuple_1[0]") {
		t.Fatal("tuple projection emission", err)
	}
	if _, err := EmitGo(m, "example"); err == nil {
		t.Fatal("unsupported backend accepted tuple concat")
	}
	for _, mutate := range []func(*Expression){
		func(v *Expression) { v.Type = left.Type }, func(v *Expression) { v.Arguments = nil },
		func(v *Expression) { v.Arguments = append(v.Arguments, effectBool(true)) },
		func(v *Expression) { v.Name = "extra" }, func(v *Expression) { v.Target = "extra" },
		func(v *Expression) { v.Operator = "extra" }, func(v *Expression) { v.Value = "extra" },
		func(v *Expression) { v.Intrinsic = "extra" }, func(v *Expression) { v.Fields = []string{"item_00"} },
		func(v *Expression) { v.TypeArguments = []Type{TypeI64} },
		func(v *Expression) { v.Arguments[0].Type = RecordType([]RecordField{{"named", TypeI64}}) },
		func(v *Expression) { v.Arguments[0].Type = DynamicArrayType(TypeI64) },
		func(v *Expression) { v.Arguments[0].Type = ArrayType(65, TypeI64) },
		func(v *Expression) {
			v.Arguments[0].Type = RecordType([]RecordField{{"item_00", OwnedScalarType(TypeI64)}})
		},
	} {
		bad := e
		bad.Arguments = append([]Expression(nil), e.Arguments...)
		mutate(&bad)
		if validateTupleConcat(Function{}, bad) == nil {
			t.Fatal("invalid tuple concat accepted", bad)
		}
	}
	parameter := Type("parameter:T")
	genericTuple := RecordType([]RecordField{{"item_00", parameter}})
	generic := Expression{Op: "tuple-concat", Type: genericTuple, Arguments: []Expression{ownedVar("input", genericTuple)}}
	function := Function{TypeParameters: []TypeParameter{{Name: "T", Constraint: "comparable"}}}
	if err := validateTupleConcat(function, generic); err != nil {
		t.Fatal(err)
	}
	function.TypeParameters[0].Constraint = ""
	if validateTupleConcat(function, generic) == nil {
		t.Fatal("unproved generic tuple copy accepted")
	}
	code := emitCPPTupleConcat(e, []string{"First()", "Second()"})
	if strings.Count(code, "First()") != 1 || strings.Count(code, "Second()") != 1 || strings.Index(code, "First()") > strings.Index(code, "Second()") {
		t.Fatal("tuple segments are not sequenced once", code)
	}
	if needsCPPSequencing(e, map[string]bool{}) {
		t.Fatal("tuple staging duplicated")
	}
	empty := Expression{Op: "record-new", Type: RecordType(nil)}
	if err := validateTupleConcat(Function{}, Expression{Op: "tuple-concat", Type: empty.Type, Arguments: []Expression{empty}}); err != nil {
		t.Fatal(err)
	}
	for _, count := range []int{64, 65} {
		args := make([]Expression, count)
		for i := range args {
			args[i] = left
		}
		fields := make([]RecordField, count)
		for i := range fields {
			fields[i] = RecordField{Name: tupleTestField(i), Type: TypeI64}
		}
		err := validateTupleConcat(Function{}, Expression{Op: "tuple-concat", Type: RecordType(fields), Arguments: args})
		if (err == nil) != (count == 64) {
			t.Fatal("tuple boundary", count, err)
		}
	}
}
func tupleTestField(i int) string {
	const digits = "0123456789"
	return "item_" + string(digits[i/10]) + string(digits[i%10])
}
