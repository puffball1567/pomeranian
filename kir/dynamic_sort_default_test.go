package kir

import (
	"strings"
	"testing"
)

func TestDynamicDefaultSortValidationAndEmission(t *testing.T) {
	for _, element := range []Type{TypeBool, TypeI8, TypeI16, TypeI32, TypeI64, TypeU8, TypeU16, TypeU32, TypeU64, TypeString} {
		typ := DynamicArrayType(element)
		e := Expression{Op: "dynamic-sorted", Type: typ, Arguments: []Expression{ownedVar("xs", typ)}}
		m := Module{Version: Version, Name: "default_sort", Memory: MemoryHosted, Entry: "entry", Functions: []Function{
			{Name: "Sort", Symbol: "sort", Parameters: []Value{{Name: "xs", Type: typ}}, Result: typ, Body: []Statement{voidDiscard(e), ownedReturn(e)}},
			{Name: "Entry", Symbol: "entry", ExportC: true, Result: TypeI64, Body: []Statement{ownedReturn(Expression{Op: "constant", Type: TypeI64, Value: "0"})}},
		}}
		data, _, err := Encode(m)
		if err != nil {
			t.Fatal(element, err)
		}
		m, err = Decode(data)
		if err != nil {
			t.Fatal(err)
		}
		out, err := EmitCPP(m)
		if err != nil || !strings.Contains(string(out), "std::sort(kir_sort_result.begin()") {
			t.Fatal(element, err)
		}
		if _, err = EmitGo(m, "sorted"); err == nil {
			t.Fatal("dynamic sort exposed to retained Go")
		}
		code := emitCPPDynamicArray(e, []string{"input()"})
		if strings.Count(code, "input()") != 1 || !strings.Contains(code, "auto kir_sort_result = kir_dynamic_arg0;") || strings.Contains(code, "kir_trap") {
			t.Fatal("lost once-only independent snapshot", code)
		}
	}
}

func TestDynamicDefaultSortRejections(t *testing.T) {
	typ := DynamicArrayType(TypeI64)
	base := Expression{Op: "dynamic-sorted", Type: typ, Arguments: []Expression{ownedVar("xs", typ)}}
	for _, mutate := range []func(*Expression){
		func(e *Expression) { e.Arguments = nil },
		func(e *Expression) { e.Arguments = append(e.Arguments, e.Arguments[0]) },
		func(e *Expression) { e.Arguments[0].Type = ArrayType(1, TypeI64) },
		func(e *Expression) { e.Type = DynamicArrayType(TypeU64) },
		func(e *Expression) { e.Name = "bad" }, func(e *Expression) { e.Target = "bad" },
		func(e *Expression) { e.Value = "bad" }, func(e *Expression) { e.Operator = "bad" },
		func(e *Expression) { e.Intrinsic = "bad" }, func(e *Expression) { e.Fields = []string{"bad"} },
		func(e *Expression) { e.TypeArguments = []Type{TypeI64} },
	} {
		e := base
		e.Arguments = append([]Expression(nil), base.Arguments...)
		mutate(&e)
		if validateDynamicCollection(e) == nil {
			t.Fatal("invalid default sort accepted", e)
		}
	}
	for _, element := range []Type{TypeF32, TypeF64, ParameterType("T"), OwnedScalarType(TypeI64), DynamicArrayType(TypeI64)} {
		typ := DynamicArrayType(element)
		if validateDynamicCollection(Expression{Op: "dynamic-sorted", Type: typ, Arguments: []Expression{ownedVar("xs", typ)}}) == nil {
			t.Fatal("non-total/unknown ordering accepted", element)
		}
	}
}
