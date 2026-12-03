package kir

import (
	"slices"
	"strings"
	"testing"
)

func TestCPPDynamicConcatStaging(t *testing.T) {
	table := DynamicArrayType(TypeString)
	fixed := ArrayType(1, TypeString)
	left := ownedVar("left", table)
	stable := Expression{Op: "record-field", Name: "tail", Type: fixed, Arguments: []Expression{
		ownedVar("record", RecordType([]RecordField{{Name: "tail", Type: fixed}})),
	}}
	right := Expression{Op: "dynamic-new", Type: table}
	call := ownedCall("Output", table)

	for _, tc := range []struct {
		name string
		args []Expression
		want []bool
	}{
		{"stable suffix", []Expression{left, stable, right}, []bool{true, true, false}},
		{"effectful suffix", []Expression{left, stable, call, left}, []bool{false, false, false, true}},
		{"nested effect", []Expression{left, {Op: "dynamic-concat", Type: table, Arguments: []Expression{left, call}}, stable}, []bool{false, false, true}},
		{"empty and repeated", []Expression{right, left, left}, []bool{false, true, true}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if got := cppDynamicConcatBorrows(tc.args); !slices.Equal(got, tc.want) {
				t.Fatalf("borrowing proof = %v, want %v", got, tc.want)
			}
		})
	}
	owned := DynamicArrayType(OwnedScalarType(TypeI64))
	if cppReadOnlyOperand(Expression{Op: "dynamic-new", Type: owned}) ||
		cppReadOnlyOperand(Expression{Op: "dynamic-concat", Type: owned}) {
		t.Fatal("copyable concat proof treated move-only storage as read-only")
	}
	e := Expression{Op: "dynamic-concat", Type: table, Arguments: []Expression{call, stable, right}}
	code := emitCPPDynamicArray(e, []string{"produce()", "record.F0", "produce_empty()"})
	for _, expected := range []string{
		"auto kir_concat_part0 = produce(); const auto& kir_concat_part1 = record.F0; auto kir_concat_part2 = produce_empty();",
		" = std::move(kir_concat_part0);",
		"{kir_concat_part1.size(), kir_concat_part2.size(), }; kir_dynamic_concat_reserve(",
		"kir_concat_result.end(), kir_concat_part1.begin(), kir_concat_part1.end()",
		"std::make_move_iterator(kir_concat_part2.begin())",
	} {
		if !strings.Contains(code, expected) {
			t.Errorf("missing %q in %s", expected, code)
		}
	}
	if strings.Contains(code, "kir_concat_part0.begin()") || strings.Count(code, "produce()") != 1 {
		t.Fatal("first owned vector was copied or evaluated twice", code)
	}
}
