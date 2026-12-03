package kir

import (
	"strings"
	"testing"
)

func TestArraySortCompareContract(t *testing.T) {
	for _, element := range []Type{TypeI64, TypeU64, TypeBool, TypeString, ArrayType(2, TypeI64), RecordType([]RecordField{{"text", TypeString}}), FunctionType([]Type{TypeI64}, TypeI64)} {
		for _, result := range []Type{TypeI8, TypeI16, TypeI32, TypeI64} {
			e := Expression{Op: "array-toSorted", Type: ArrayType(0, element), Arguments: []Expression{
				{Op: "array-new", Type: ArrayType(0, element)},
				{Op: "function-nil", Type: FunctionType([]Type{element, element}, result)},
			}}
			m := testRecordModule()
			m.Memory = MemoryHosted
			m.Functions[0].Body = []Statement{ownedReturn(Expression{Op: "array-len", Type: TypeI64, Arguments: []Expression{e}})}
			out, err := EmitCPP(m)
			if err != nil {
				t.Fatal(err)
			}
			if !strings.Contains(string(out), "kir_sort_work") || !strings.Contains(string(out), "kir_sort_right++") || strings.Contains(string(out), "std::sort(kir_sort") {
				t.Fatal("bounded index merging missing")
			}
			if !expressionHasForeignEffects(e, nil) || needsCPPSequencing(e, nil) {
				t.Fatal("incorrect comparator sequencing")
			}
			if _, err := EmitGo(m, "sample"); err == nil {
				t.Fatal("retained Go output accepted comparator sort")
			}
			for _, mutate := range []func(*Expression){
				func(v *Expression) { v.Type = ArrayType(1, element) },
				func(v *Expression) { v.Arguments = nil },
				func(v *Expression) { v.Name = "bad" },
				func(v *Expression) { v.Arguments[1].Type = FunctionType([]Type{element}, result) },
				func(v *Expression) { v.Arguments[1].Type = FunctionType([]Type{element, element, TypeI64}, result) },
				func(v *Expression) { v.Arguments[1].Type = FunctionType([]Type{element, element}, TypeU64) },
				func(v *Expression) { v.Arguments[1].Type = FunctionType([]Type{element, element}, TypeBool) },
				func(v *Expression) { v.Arguments[1].Type = FunctionType([]Type{element, element}, TypeVoid) },
			} {
				bad := e
				bad.Arguments = append([]Expression(nil), e.Arguments...)
				mutate(&bad)
				if validateArrayAlgorithm(bad) == nil {
					t.Fatal("invalid comparator contract accepted")
				}
			}
			e.Arguments[1].Type = FunctionType([]Type{TypeBool, element, element}, result)
			e.Arguments = append(e.Arguments, effectBool(true))
			if err := validateArrayAlgorithm(e); err != nil {
				t.Fatal(err)
			}
			code := emitCPPArraySortCompare(e, []string{"input()", "comparator()", "capture()"})
			if !strings.Contains(code, "kir_sort_callback(kir_sort_capture_0, kir_sort_input[kir_sort_order[kir_sort_left]], kir_sort_input[kir_sort_order[kir_sort_right]])") {
				t.Fatal("capture or comparator argument order lost")
			}
		}
	}
}
