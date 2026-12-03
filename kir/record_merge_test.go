package kir

import (
	"strings"
	"testing"
)

func TestRecordMergeContract(t *testing.T) {
	left := Expression{Op: "record-new", Type: RecordType([]RecordField{{"value", TypeI64}}), Fields: []string{"value"}, Arguments: []Expression{{Op: "constant", Type: TypeI64, Value: "7"}}}
	right := Expression{Op: "record-new", Type: RecordType([]RecordField{{"value", TypeBool}}), Fields: []string{"value"}, Arguments: []Expression{effectBool(true)}}
	e := Expression{Op: "record-merge", Type: right.Type, Arguments: []Expression{left, right}}
	m := testRecordModule()
	zero := Expression{Op: "constant", Type: TypeI64, Value: "0"}
	m.Functions[0].Body = []Statement{{Op: "discard", Value: &e}, ownedReturn(zero)}
	out, err := EmitCPP(m)
	if err != nil || !strings.Contains(string(out), "kir_merge_result.F0 = kir_merge_1.F0") {
		t.Fatalf("last field type: %v", err)
	}
	if _, err := EmitGo(m, "sample"); err == nil {
		t.Fatal("unsupported backend accepted")
	}
	for _, mutate := range []func(*Expression){
		func(v *Expression) { v.Type = left.Type }, func(v *Expression) { v.Arguments = nil },
		func(v *Expression) { v.Arguments = append(v.Arguments, effectBool(true)) }, func(v *Expression) { v.Name = "unexpected" },
		func(v *Expression) { v.Fields = []string{"value"} },
	} {
		bad := e
		bad.Arguments = append([]Expression(nil), e.Arguments...)
		mutate(&bad)
		if validateRecordMerge(bad) == nil {
			t.Fatal("invalid merge contract accepted")
		}
	}
	empty := Expression{Op: "record-new", Type: RecordType(nil)}
	if err := validateRecordMerge(Expression{Op: "record-merge", Type: empty.Type, Arguments: []Expression{empty}}); err != nil {
		t.Fatal(err)
	}
}
