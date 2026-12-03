package kir

import (
	"strings"
	"testing"
)

func TestArraySortByContract(t *testing.T) {
	for _, key := range []Type{TypeI8, TypeI16, TypeI32, TypeI64, TypeU8, TypeU16, TypeU32, TypeU64, TypeBool, TypeString} {
		e := Expression{Op: "array-toSortedBy", Type: ArrayType(0, TypeI64), Arguments: []Expression{
			{Op: "array-new", Type: ArrayType(0, TypeI64)},
			{Op: "function-nil", Type: FunctionType([]Type{TypeI64}, key)},
		}}
		m := testRecordModule()
		m.Memory = MemoryHosted
		m.Functions[0].Body = []Statement{ownedReturn(Expression{Op: "array-len", Type: TypeI64, Arguments: []Expression{e}})}
		out, err := EmitCPP(m)
		if err != nil {
			t.Fatal(err)
		}
		if !strings.Contains(string(out), "return left < right;") || strings.Count(string(out), "= kir_key_callback(") != 1 {
			t.Fatal("stable/cached projection missing")
		}
		if !expressionHasForeignEffects(e, nil) || needsCPPSequencing(e, nil) {
			t.Fatal("incorrect callback sequencing")
		}
		if _, err := EmitGo(m, "sample"); err == nil {
			t.Fatal("unsupported backend accepted")
		}
		for _, mutate := range []func(*Expression){
			func(v *Expression) { v.Type = ArrayType(1, TypeI64) }, func(v *Expression) { v.Arguments = nil },
			func(v *Expression) { v.Name = "unexpected" }, func(v *Expression) { v.Arguments[1].Type = FunctionType([]Type{TypeI64}, ArrayType(1, TypeI64)) },
		} {
			bad := e
			bad.Arguments = append([]Expression(nil), e.Arguments...)
			mutate(&bad)
			if validateArrayAlgorithm(bad) == nil {
				t.Fatal("invalid key sort accepted")
			}
		}
		e.Arguments[1].Type = FunctionType([]Type{TypeBool, TypeI64, TypeI64}, key)
		e.Arguments = append(e.Arguments, effectBool(true))
		if err := validateArrayAlgorithm(e); err != nil {
			t.Fatal(err)
		}
		indexed := emitCPPArraySortBy(e, []string{"input()", "callback()", "capture()"})
		if !strings.Contains(indexed, "kir_key_callback(kir_key_capture_0, kir_key_input[kir_key_index], static_cast<std::int64_t>(kir_key_index))") {
			t.Fatal("indexed capture lost")
		}
	}
}
