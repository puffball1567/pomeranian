package kir

import (
	"strings"
	"testing"
)

func TestArrayBucketValidation(t *testing.T) {
	array := DynamicArrayType(TypeI64)
	partition := RecordType([]RecordField{{"accepted", array}, {"rejected", array}})
	for _, rule := range []struct {
		op             string
		result, output Type
	}{
		{"array-partition", TypeBool, partition},
		{"array-groupBy", TypeI64, MapType(TypeI64, array)},
		{"array-groupBy", TypeString, MapType(TypeString, array)},
	} {
		for _, input := range []Type{array, ArrayType(0, TypeI64), ArrayType(4, TypeI64)} {
			callback := Expression{Op: "function-ref", Type: FunctionType([]Type{TypeI64, TypeI64}, rule.result)}
			expr := Expression{Op: rule.op, Type: rule.output, Arguments: []Expression{ownedVar("input", input), callback}}
			if err := validateArrayAlgorithm(expr); err != nil {
				t.Fatal(rule.op, input, err)
			}
			for _, invalidate := range []func(*Expression){
				func(e *Expression) { e.Type = array },
				func(e *Expression) { e.Arguments[1].Op = "function-nil" },
				func(e *Expression) { e.Arguments[1].Type = FunctionType([]Type{TypeI64, TypeU8}, rule.result) },
				func(e *Expression) { e.Arguments[1].Type = FunctionType([]Type{TypeI64}, TypeF64) },
				func(e *Expression) { e.Arguments[0].Type = DynamicArrayType(OwnedScalarType(TypeI64)) },
			} {
				bad := expr
				bad.Arguments = append([]Expression(nil), expr.Arguments...)
				invalidate(&bad)
				if validateArrayAlgorithm(bad) == nil {
					t.Fatal("accepted invalid array bucketing", bad)
				}
			}
		}
	}
}

func TestArrayBucketEmission(t *testing.T) {
	array := DynamicArrayType(TypeString)
	for _, op := range []string{"array-partition", "array-groupBy"} {
		e := Expression{Op: op, Type: MapType(TypeI64, array), Arguments: []Expression{
			ownedVar("input", array), {Op: "function-ref", Type: FunctionType([]Type{TypeString, TypeString, TypeI64}, TypeI64)},
			ownedVar("capture", TypeString),
		}}
		if op == "array-partition" {
			e.Type = RecordType([]RecordField{{"accepted", array}, {"rejected", array}})
			e.Arguments[1].Type = FunctionType([]Type{TypeString, TypeString, TypeI64}, TypeBool)
		}
		code := emitCPPArrayAlgorithm(e, []string{"input()", "callback()", "capture()"})
		offset := 0
		for _, part := range []string{
			"input()", "callback()", "capture()", "kir_bucket_input.begin()", "std::move(*kir_bucket_item)",
			"kir_bucket_callback(kir_bucket_capture_0, kir_bucket_value, static_cast<std::int64_t>(kir_bucket_index))",
			"kir_bucket_target.push_back(std::move(kir_bucket_value))",
		} {
			position := strings.Index(code[offset:], part)
			if position < 0 || strings.Count(code, part) != 1 {
				t.Fatal("missing or misordered bucketing operation", op, part, code)
			}
			offset += position + len(part)
		}
	}
}
