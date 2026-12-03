package kir

import (
	"strings"
	"testing"
)

func TestDynamicReplaceRangeValidation(t *testing.T) {
	array := DynamicArrayType(TypeString)
	for _, op := range []string{"dynamic-replace-range", "dynamic-exchange-range"} {
		for _, segment := range []Type{ArrayType(0, TypeString), ArrayType(3, TypeString), array} {
			expr := Expression{Op: op, Type: dynamicRangeEditResult(op, array), Arguments: []Expression{
				ownedVar("array", array), ownedVar("start", TypeU64), ownedVar("count", TypeI8), ownedVar("items", segment),
			}}
			if err := validateDynamicReplaceRange(Function{}, expr); err != nil {
				t.Fatal(op, segment, err)
			}
			for _, change := range []func(*Expression){
				func(e *Expression) { e.Arguments = e.Arguments[:3] },
				func(e *Expression) { e.Arguments[1].Type = TypeF64 },
				func(e *Expression) { e.Arguments[2].Type = TypeBool },
				func(e *Expression) { e.Arguments[3].Type = DynamicArrayType(TypeI64) },
				func(e *Expression) { e.Arguments[3].Type = TypeString },
				func(e *Expression) { e.Type = array },
				func(e *Expression) { e.Target = "foreign" },
			} {
				bad := expr
				bad.Arguments = append([]Expression(nil), expr.Arguments...)
				change(&bad)
				if validateDynamicReplaceRange(Function{}, bad) == nil {
					t.Fatal("accepted an invalid range replacement", bad)
				}
			}
		}
	}
}

func TestDynamicReplaceRangeEmission(t *testing.T) {
	array := DynamicArrayType(TypeString)
	for _, op := range []string{"dynamic-replace-range", "dynamic-exchange-range"} {
		expr := Expression{Op: op, Type: dynamicRangeEditResult(op, array), Arguments: []Expression{
			ownedVar("input", array), ownedVar("start", TypeU64), ownedVar("count", TypeI64), ownedVar("items", array),
		}}
		code := emitCPPDynamicReplaceRange(expr, []string{"receiver()", "start()", "count()", "items"})
		if !strings.Contains(code, "const auto& kir_edit_items = items;") {
			t.Fatal("stable replacement segment was not borrowed", code)
		}
		offset := 0
		for _, token := range []string{
			"receiver()", "start()", "count()", "kir_edit_items = items;",
			"kir_dynamic_in_range(", "kir_dynamic_count_fits(", "kir_edit_values.max_size() -",
			"kir_edit_values.begin()", "std::copy_n(",
		} {
			i := strings.Index(code[offset:], token)
			if i < 0 || strings.Count(code, token) != 1 {
				t.Fatal("missing or misordered range operation", op, token, code)
			}
			offset += i + len(token)
		}
		if strings.Contains(code, "kir_edit_removed.reserve(") != (op == "dynamic-exchange-range") {
			t.Fatal("unexpected removed segment allocation", op, code)
		}
		expr.Arguments[3] = Expression{Op: "call", Type: array, Target: "create"}
		code = emitCPPDynamicReplaceRange(expr, []string{"receiver()", "start()", "count()", "create()"})
		if strings.Count(code, "create()") != 1 || !strings.Contains(code, "std::make_move_iterator(kir_edit_items.begin())") {
			t.Fatal("expected a once-evaluated staging buffer that can be consumed", code)
		}
	}
}
