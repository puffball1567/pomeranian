package kir

import (
	"strings"
	"testing"
)

func TestArraySetOperationsValidation(t *testing.T) {
	for _, op := range []string{"array-distinct", "array-union", "array-intersection", "array-difference"} {
		for _, element := range []Type{TypeString, TypeI64, TypeBool} {
			array := DynamicArrayType(element)
			e := Expression{Op: op, Type: array, Arguments: []Expression{ownedVar("left", array)}}
			if op != "array-distinct" {
				e.Arguments = append(e.Arguments, ownedVar("right", ArrayType(4, element)))
			}
			if err := validateArraySetOperation(Function{}, e); err != nil {
				t.Fatal(op, element, err)
			}
			for _, change := range []func(*Expression){
				func(e *Expression) { e.Arguments = e.Arguments[:0] },
				func(e *Expression) { e.Arguments[0].Type = DynamicArrayType(TypeF64) },
				func(e *Expression) { e.Arguments[0].Type = DynamicArrayType(OwnedScalarType(TypeI64)) },
				func(e *Expression) { e.Type = ArrayType(4, element) },
				func(e *Expression) { e.TypeArguments = []Type{element} },
			} {
				bad := e
				bad.Arguments = append([]Expression(nil), e.Arguments...)
				change(&bad)
				if validateArraySetOperation(Function{}, bad) == nil {
					t.Fatal("accepted invalid array set operation", bad)
				}
			}
		}
	}
}

func TestArrayDistinctByValidation(t *testing.T) {
	element := DynamicArrayType(TypeString)
	array := DynamicArrayType(element)
	e := Expression{Op: "array-distinctBy", Type: array, Arguments: []Expression{
		ownedVar("rows", ArrayType(4, element)),
		{Op: "function-ref", Type: FunctionType([]Type{element, TypeI64}, TypeString)},
	}}
	if err := validateArrayAlgorithm(e); err != nil {
		t.Fatal(err)
	}
	for _, typ := range []Type{TypeF64, element, TypeVoid} {
		e.Arguments[1].Type = FunctionType([]Type{element, TypeI64}, typ)
		if validateArrayAlgorithm(e) == nil {
			t.Fatal("accepted unsupported distinctBy key type", typ)
		}
	}
}

func TestArraySetOperationsEmission(t *testing.T) {
	array := DynamicArrayType(TypeString)
	e := Expression{Op: "array-union", Type: array, Arguments: []Expression{
		ownedVar("left", array), {Op: "call", Type: array, Target: "source"},
	}}
	code := emitCPPArraySetOperation(e, []string{"left", "source()"})
	if !strings.Contains(code, "auto kir_set_left = left; auto kir_set_right = source();") ||
		strings.Count(code, "source()") != 1 || strings.Count(code, "kir_set_seen.insert(kir_set_item).second") != 2 ||
		strings.Count(code, "push_back(std::move(kir_set_item))") != 2 {
		t.Fatal("union did not stage operands before moving distinct payloads once", code)
	}
	e.Op = "array-intersection"
	e.Arguments[1] = ownedVar("right", array)
	code = emitCPPArraySetOperation(e, []string{"left", "right"})
	if !strings.Contains(code, "const auto& kir_set_left = left; const auto& kir_set_right = right;") ||
		!strings.Contains(code, "kir_set_seen.erase(kir_set_item) != 0") || strings.Contains(code, "std::move(kir_set_item)") {
		t.Fatal("intersection did not consume keys from its private table while borrowing arrays", code)
	}
}

func TestArrayNativeEnumSetKeys(t *testing.T) {
	mode := NativeEnumType("enums.hpp", "native::Mode", TypeU8)
	array := DynamicArrayType(mode)
	e := Expression{Op: "array-distinct", Type: array, Arguments: []Expression{ownedVar("modes", array)}}
	if err := validateArraySetOperation(Function{}, e); err != nil {
		t.Fatal(err)
	}
	code := emitCPPArraySetOperation(e, []string{"modes"})
	if !strings.Contains(code, "std::unordered_set<std::underlying_type_t<native::Mode>>") ||
		!strings.Contains(code, "static_cast<std::underlying_type_t<native::Mode>>(kir_set_item)") {
		t.Fatal("native enum set keys must use their underlying values", code)
	}
}
