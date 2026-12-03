package kir

import (
	"strings"
	"testing"
)

func TestDynamicRemoveRangeKIR(t *testing.T) {
	for _, op := range []string{"dynamic-extract-range", "dynamic-erase-range"} {
		for _, element := range []Type{
			TypeBool, TypeString, DynamicArrayType(TypeString),
			RecordType([]RecordField{{"items", DynamicArrayType(TypeI64)}}),
		} {
			array := DynamicArrayType(element)
			e := Expression{Op: op, Type: dynamicRangeEditResult(op, array), Arguments: []Expression{
				ownedVar("input", array), ownedVar("start", TypeI64), ownedVar("count", TypeU64),
			}}
			if err := validateDynamicRemoveRange(Function{}, e); err != nil {
				t.Fatal(op, element, err)
			}
			for _, change := range []func(*Expression){
				func(e *Expression) { e.Arguments = e.Arguments[:2] },
				func(e *Expression) { e.Arguments[0].Type = ArrayType(1, element) },
				func(e *Expression) { e.Arguments[1].Type = TypeBool },
				func(e *Expression) { e.Arguments[2].Type = TypeF64 },
				func(e *Expression) { e.Type = array },
				func(e *Expression) { e.TypeArguments = []Type{element} },
			} {
				bad := e
				bad.Arguments = append([]Expression(nil), e.Arguments...)
				change(&bad)
				if validateDynamicRemoveRange(Function{}, bad) == nil {
					t.Fatal("accepted malformed range removal", bad)
				}
			}
		}
		array := DynamicArrayType(OwnedScalarType(TypeString))
		invalid := Expression{Op: op, Type: dynamicRangeEditResult(op, array), Arguments: []Expression{
			ownedVar("input", array), ownedVar("start", TypeI64), ownedVar("count", TypeI64),
		}}
		if validateDynamicRemoveRange(Function{}, invalid) == nil {
			t.Fatal("accepted move-only input on the copyable path")
		}
	}
}

func TestDynamicRemoveRangeEmission(t *testing.T) {
	array := DynamicArrayType(TypeString)
	for _, op := range []string{"dynamic-extract-range", "dynamic-erase-range"} {
		e := Expression{Op: op, Type: dynamicRangeEditResult(op, array), Arguments: []Expression{
			ownedVar("input", array), ownedVar("start", TypeU64), ownedVar("count", TypeI64),
		}}
		code := emitCPPDynamicRemoveRange(e, []string{"receiver()", "start()", "count()"})
		offset := 0
		for _, token := range []string{
			"receiver()", "start()", "count()",
			"kir_dynamic_in_range(kir_remove_rest, kir_remove_start, true)",
			"kir_dynamic_count_fits(kir_remove_count, kir_remove_rest.size() - kir_remove_offset)",
			"if (kir_remove_count == 0)", "kir_remove_rest.begin()", "kir_remove_rest.erase(",
		} {
			i := strings.Index(code[offset:], token)
			if i < 0 || strings.Count(code, token) != 1 {
				t.Fatal("missing or misordered range operation", op, token, code)
			}
			offset += i + len(token)
		}
		if strings.Contains(code, "kir_remove_value.reserve(") != (op == "dynamic-extract-range") {
			t.Fatal("removed storage must only be constructed for extraction", op, code)
		}
	}
}
