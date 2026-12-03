package kir

import (
	"strings"
	"testing"
)

func TestDynamicArrayInsertKIR(t *testing.T) {
	for _, element := range []Type{
		TypeU8, TypeBool, TypeString, DynamicArrayType(TypeString),
		RecordType([]RecordField{{"text", TypeString}}), FunctionType([]Type{TypeI64}, TypeI64),
	} {
		array := DynamicArrayType(element)
		for _, count := range []int{1, 64} {
			args := []Expression{ownedVar("input", array), ownedVar("index", TypeU64)}
			for range count {
				args = append(args, ownedVar("item", element))
			}
			e := Expression{Op: "dynamic-insert", Type: dynamicArrayResult(array), Arguments: args}
			if err := validateDynamicInsert(Function{}, e); err != nil {
				t.Fatal(element, count, err)
			}
			for _, change := range []func(*Expression){
				func(e *Expression) { e.Arguments = e.Arguments[:2] },
				func(e *Expression) { e.Arguments[0].Type = ArrayType(1, element) },
				func(e *Expression) { e.Arguments[1].Type = TypeBool },
				func(e *Expression) { e.Arguments[2].Type = TypeVoid },
				func(e *Expression) { e.Type = array },
				func(e *Expression) { e.TypeArguments = []Type{element} },
			} {
				invalid := e
				invalid.Arguments = append([]Expression(nil), e.Arguments...)
				change(&invalid)
				if validateDynamicInsert(Function{}, invalid) == nil {
					t.Fatal("accepted malformed insertion", invalid)
				}
			}
			if count == 64 {
				e.Arguments = append(e.Arguments, ownedVar("extra", element))
				if validateDynamicInsert(Function{}, e) == nil {
					t.Fatal("accepted 65 insertions")
				}
			}
		}
	}
	var element, index = ParameterType("T"), ParameterType("I")
	array := DynamicArrayType(element)
	e := Expression{Op: "dynamic-insert", Type: dynamicArrayResult(array), Arguments: []Expression{
		ownedVar("input", array), ownedVar("index", index), ownedVar("item", element),
	}}
	f := Function{TypeParameters: []TypeParameter{{Name: "T", Constraint: "comparable"}, {Name: "I", Constraint: "integer"}}}
	if err := validateDynamicInsert(f, e); err != nil {
		t.Fatal("rejected bounded generic insertion", err)
	}
	f.TypeParameters[0].Constraint = "any"
	if validateDynamicInsert(f, e) == nil {
		t.Fatal("accepted unproved generic copy")
	}
}

func TestDynamicArrayInsertEmission(t *testing.T) {
	array := DynamicArrayType(TypeString)
	e := Expression{Op: "dynamic-insert", Type: dynamicArrayResult(array), Arguments: []Expression{
		ownedVar("input", array), ownedVar("index", TypeU64), ownedVar("item", TypeString), ownedVar("other", TypeString),
	}}
	code := emitCPPDynamicInsert(e, []string{"receiver()", "position()", "first()", "second()"})
	offset := 0
	for _, token := range []string{
		"receiver()", "position()", "first()", "second()",
		"kir_dynamic_in_range(kir_insert_values, kir_insert_index, true)",
		"max_size() - kir_insert_values.size()", "kir_insert_values.insert(",
		"std::make_move_iterator", "kir_insert_result.F0 = true",
	} {
		i := strings.Index(code[offset:], token)
		if i < 0 || strings.Count(code, token) != 1 && token != "std::make_move_iterator" {
			t.Fatal("missing or misordered insertion operation", token, code)
		}
		offset += i + len(token)
	}
}

func TestDynamicArrayInsertAllKIR(t *testing.T) {
	array := DynamicArrayType(TypeString)
	for _, segment := range []Type{ArrayType(0, TypeString), ArrayType(3, TypeString), array} {
		e := Expression{Op: "dynamic-insert-all", Type: dynamicArrayResult(array), Arguments: []Expression{
			ownedVar("input", array), ownedVar("index", TypeU8), ownedVar("items", segment),
		}}
		if err := validateDynamicInsert(Function{}, e); err != nil {
			t.Fatal(segment, err)
		}
		for _, invalidType := range []Type{TypeString, ArrayType(0, TypeU8), DynamicArrayType(TypeBool)} {
			bad := e
			bad.Arguments = append([]Expression(nil), e.Arguments...)
			bad.Arguments[2].Type = invalidType
			if validateDynamicInsert(Function{}, bad) == nil {
				t.Fatal("accepted incompatible insertion segment", invalidType)
			}
		}
		bad := e
		bad.Arguments = append(bad.Arguments, ownedVar("extra", segment))
		if validateDynamicInsert(Function{}, bad) == nil {
			t.Fatal("accepted a second insertion segment")
		}
	}
}

func TestDynamicArrayInsertAllEmission(t *testing.T) {
	array := DynamicArrayType(TypeBool)
	e := Expression{Op: "dynamic-insert-all", Type: dynamicArrayResult(array), Arguments: []Expression{
		ownedVar("input", array), ownedVar("index", TypeI64), ownedVar("items", array),
	}}
	code := emitCPPDynamicInsert(e, []string{"receiver()", "position()", "items"})
	if !strings.Contains(code, "const auto& kir_insert_items = items;") ||
		!strings.Contains(code, "kir_insert_items.begin(), kir_insert_items.end()") ||
		strings.Contains(code, "make_move_iterator") {
		t.Fatal("stable segment was not borrowed", code)
	}
	e.Arguments[2] = ownedCall("Make", array)
	code = emitCPPDynamicInsert(e, []string{"receiver()", "position()", "segment()"})
	offset := 0
	for _, token := range []string{
		"receiver()", "position()", "auto kir_insert_items = segment();",
		"kir_insert_items.size() > kir_insert_values.max_size() - kir_insert_values.size()",
		"if (kir_insert_items.empty())", "std::make_move_iterator(kir_insert_items.begin())",
	} {
		i := strings.Index(code[offset:], token)
		if i < 0 || strings.Count(code, token) != 1 {
			t.Fatal("missing or misordered insertion operation", token, code)
		}
		offset += i + len(token)
	}
}
