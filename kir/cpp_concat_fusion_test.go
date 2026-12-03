package kir

import (
	"strings"
	"testing"
)

func TestCPPConcatFusionStagesLeavesInSourceOrder(t *testing.T) {
	fixed := ArrayType(1, TypeString)
	owning := DynamicArrayType(TypeString)
	inner := Expression{Op: "array-concat", Type: ArrayType(2, TypeString), Arguments: []Expression{
		ownedVar("first", fixed), ownedVar("second", fixed),
	}}
	call := Expression{Op: "call", Target: "Next", Type: owning}
	functions := map[string]Function{"Next": {Name: "Next", Symbol: "Next", Result: owning}}
	expression := Expression{Op: "dynamic-concat", Type: owning, Arguments: []Expression{inner, call}}
	code, err := emitCPPExpression(expression, map[string]string{"first": "a", "second": "b"}, functions)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(code, "auto kir_concat_part0 = a; auto kir_concat_part1 = b; auto kir_concat_part2 = ") ||
		strings.Contains(code, "kir_concat_arg0") ||
		strings.Count(code, "kir_dynamic_concat_reserve(kir_concat_result") != 1 {
		t.Fatalf("expected one concat and snapshots before the call: %s", code)
	}
	if expression.Arguments[0].Op != "array-concat" || len(expression.Arguments) != 2 {
		t.Fatal("C++ emission changed the original KIR")
	}
}

func TestCPPConcatFusionArityAndTypeBoundaries(t *testing.T) {
	for _, test := range []struct {
		name    string
		element Type
		count   int
		want    int
	}{
		{"expand to limit", TypeU8, 63, 64},
		{"keep inner group", TypeU8, 64, 64},
		{"expand fixed string rows", ArrayType(2, TypeString), 2, 3},
		{"keep owning string rows", DynamicArrayType(TypeString), 2, 2},
		{"keep record copies", RecordType([]RecordField{{Name: "value", Type: TypeU8}}), 2, 2},
		{"keep Box transfers", OwnedScalarType(TypeI64), 2, 2},
	} {
		t.Run(test.name, func(t *testing.T) {
			collection := DynamicArrayType(test.element)
			leaf := ownedVar("source", collection)
			inner := Expression{Op: "dynamic-concat", Type: collection, Arguments: []Expression{leaf, leaf}}
			expression := Expression{Op: "dynamic-concat", Type: collection, Arguments: make([]Expression, test.count)}
			expression.Arguments[0] = inner
			for i := 1; i < test.count; i++ {
				expression.Arguments[i] = leaf
			}
			got := fuseCPPConcat(expression)
			if len(got.Arguments) != test.want {
				t.Fatalf("got %d operands, want %d", len(got.Arguments), test.want)
			}
			if expanded := got.Arguments[0].Op == "variable"; expanded != (test.want > test.count) {
				t.Fatalf("unexpected first operand %s", got.Arguments[0].Op)
			}
		})
	}
}
