package kir

import (
	"strings"
	"testing"
)

func TestArrayAlgorithmsContract(t *testing.T) {
	input := Expression{Op: "array-new", Type: ArrayType(0, TypeI64)}
	for _, op := range []string{"array-map", "array-reduce", "array-reduceRight", "array-every", "array-some", "array-findIndex", "array-findLastIndex", "array-countIf"} {
		params, result := []Type{TypeI64}, TypeBool
		typ := TypeBool
		if op == "array-findIndex" || op == "array-findLastIndex" || op == "array-countIf" {
			typ = TypeI64
		}
		if op == "array-map" {
			result = TypeI64
			typ = ArrayType(0, TypeI64)
		}
		if op == "array-reduce" || op == "array-reduceRight" {
			params = []Type{TypeI64, TypeI64}
			result = TypeI64
			typ = TypeI64
		}
		e := Expression{Op: op, Type: typ, Arguments: []Expression{input, {Op: "function-nil", Type: FunctionType(params, result)}}}
		if op == "array-reduce" || op == "array-reduceRight" {
			e.Arguments = append(e.Arguments, Expression{Op: "constant", Type: TypeI64, Value: "0"})
		}
		value := e
		if op == "array-map" {
			value = Expression{Op: "array-len", Type: TypeI64, Arguments: []Expression{e}}
		}
		m := testRecordModule()
		m.Functions = []Function{{Name: "result", Symbol: "result", Result: value.Type, ExportC: true, Body: []Statement{{Op: "return", Value: &value}}}}
		if err := Validate(m); err != nil {
			t.Fatal(err)
		}
		out, err := EmitCPP(m)
		if err != nil || !strings.Contains(string(out), "kir_algo_callback == nullptr") {
			t.Fatalf("emit: %v", err)
		}
		if _, err := EmitGo(m, "sample"); err == nil {
			t.Fatal("unsupported backend accepted")
		}
		if !expressionHasForeignEffects(e, nil) || !foreignStatefulFunctions(functionMap(m))["result"] {
			t.Fatal("callback effects not propagated")
		}
		indexed := append(append([]Type{}, params...), TypeI64)
		e.Arguments[1].Type = FunctionType(indexed, result)
		if err := validateArrayAlgorithm(e); err != nil {
			t.Fatal(err)
		}
		args := []string{"input", "callback"}
		if len(e.Arguments) == 3 {
			args = append(args, "seed")
		}
		if !strings.Contains(emitCPPArrayAlgorithm(e, args), ", static_cast<std::int64_t>(kir_algo_index)") {
			t.Fatal("index argument missing")
		}
		indexed[len(indexed)-1] = TypeBool
		e.Arguments[1].Type = FunctionType(indexed, result)
		if validateArrayAlgorithm(e) == nil {
			t.Fatal("non-int64 index accepted")
		}
		e.Arguments[1].Type = FunctionType(params, result)
		e.Type = TypeVoid
		if validateArrayAlgorithm(e) == nil {
			t.Fatal("wrong result accepted")
		}
		e.Arguments = nil
		if validateArrayAlgorithm(e) == nil {
			t.Fatal("arity accepted")
		}
	}
}
