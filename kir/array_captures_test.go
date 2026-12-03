package kir

import (
	"strings"
	"testing"
)

func TestArrayCapturesContract(t *testing.T) {
	input := Expression{Op: "array-new", Type: ArrayType(0, TypeI64)}
	number := Expression{Op: "constant", Type: TypeI64, Value: "1"}
	for _, op := range []string{"array-map", "array-reduce", "array-reduceRight", "array-every", "array-some", "array-findIndex", "array-findLastIndex", "array-countIf", "array-forEach"} {
		params := []Type{TypeI64, TypeBool, TypeI64}
		result := TypeBool
		typ := TypeI64
		if op == "array-map" {
			result = TypeI64
			typ = ArrayType(0, TypeI64)
		}
		if op == "array-every" || op == "array-some" {
			typ = TypeBool
		}
		if op == "array-forEach" {
			result = TypeVoid
			typ = TypeVoid
		}
		reduce := op == "array-reduce" || op == "array-reduceRight"
		if reduce {
			params = append(params, TypeI64)
			result = TypeI64
		}
		e := Expression{Op: op, Type: typ, Arguments: []Expression{input, {Op: "function-nil", Type: FunctionType(params, result)}}}
		args := []string{"input()", "callback()"}
		if reduce {
			e.Arguments = append(e.Arguments, number)
			args = append(args, "seed()")
		}
		e.Arguments = append(e.Arguments, number, effectBool(true))
		args = append(args, "capture0()", "capture1()")
		if err := validateArrayAlgorithm(e); err != nil {
			t.Fatal(err)
		}
		out := emitCPPArrayAlgorithm(e, args)
		if !strings.Contains(out, "kir_algo_callback(kir_algo_capture_0, kir_algo_capture_1, ") {
			t.Fatal("capture prefix missing")
		}
		if reduce && strings.Index(out, "capture1()") > strings.Index(out, "seed()") {
			t.Fatal("seed before environment")
		}
		probe := e
		probe.Arguments = append([]Expression(nil), e.Arguments...)
		probe.Arguments[len(probe.Arguments)-1] = Expression{Op: "call", Type: TypeBool, Target: "capture_effect"}
		if needsCPPSequencing(probe, map[string]bool{"capture_effect": true}) {
			t.Fatal("algorithm needs its own environment ordering")
		}
		indexed := append(append([]Type{}, params...), TypeI64)
		e.Arguments[1].Type = FunctionType(indexed, result)
		if err := validateArrayAlgorithm(e); err != nil {
			t.Fatal(err)
		}
		if !strings.Contains(emitCPPArrayAlgorithm(e, args), "static_cast<std::int64_t>(kir_algo_index)") {
			t.Fatal("index lost after captures")
		}
		e.Arguments[len(e.Arguments)-1].Type = TypeI64
		if validateArrayAlgorithm(e) == nil {
			t.Fatal("capture type mismatch accepted")
		}
	}
}
