package kir

import (
	"strings"
	"testing"
)

func TestArrayForEachContract(t *testing.T) {
	e := Expression{Op: "array-forEach", Type: TypeVoid, Arguments: []Expression{
		{Op: "array-new", Type: ArrayType(0, TypeI64)},
		{Op: "function-nil", Type: FunctionType([]Type{TypeI64}, TypeVoid)},
	}}
	m := testRecordModule()
	zero := Expression{Op: "constant", Type: TypeI64, Value: "0"}
	m.Functions = []Function{{Name: "result", Symbol: "result", Result: TypeI64, ExportC: true, Body: []Statement{{Op: "discard", Value: &e}, {Op: "return", Value: &zero}}}}
	if err := Validate(m); err != nil {
		t.Fatal(err)
	}
	out, err := EmitCPP(m)
	if err != nil || !strings.Contains(string(out), "kir_algo_callback(kir_algo_input[kir_algo_index]);") || !strings.Contains(string(out), "} return ;") {
		t.Fatalf("void emission: %v", err)
	}
	if !expressionHasForeignEffects(e, nil) || !foreignStatefulFunctions(functionMap(m))["result"] {
		t.Fatal("callback effects not propagated")
	}
	if _, err := EmitGo(m, "sample"); err == nil {
		t.Fatal("unsupported backend accepted")
	}
	for _, mutate := range []func(*Expression){
		func(v *Expression) { v.Type = TypeI64 },
		func(v *Expression) { v.Name = "unexpected" },
		func(v *Expression) { v.Arguments = nil },
		func(v *Expression) { v.Arguments[1].Type = FunctionType([]Type{TypeI64}, TypeBool) },
		func(v *Expression) { v.Arguments[1].Type = FunctionType([]Type{TypeI64, TypeU64}, TypeVoid) },
	} {
		bad := e
		bad.Arguments = append([]Expression(nil), e.Arguments...)
		mutate(&bad)
		if validateArrayAlgorithm(bad) == nil {
			t.Fatal("invalid forEach contract accepted")
		}
	}
}
