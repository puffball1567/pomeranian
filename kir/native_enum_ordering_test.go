package kir

import (
	"bytes"
	"strings"
	"testing"
)

func TestNativeEnumOrdering(t *testing.T) {
	p := ParameterType("T")
	less := Function{Name: "Less", Symbol: "less", TypeParameters: []TypeParameter{{Name: "T", Constraint: "ordered"}}, Parameters: []Value{{Name: "a", Type: p}, {Name: "b", Type: p}}, Result: TypeBool, Body: []Statement{ownedReturn(effectBinary("<", TypeBool, ownedVar("a", p), ownedVar("b", p)))}}
	for _, base := range []Type{TypeI8, TypeI16, TypeI32, TypeI64, TypeU8, TypeU16, TypeU32, TypeU64} {
		e := NativeEnumType("ordering.hpp", "api::Mode", base)
		if !satisfiesTypeParameterConstraint(less, e, "ordered") || !totalOrderValueType(Function{}, e) {
			t.Fatal("native enum ordering rejected", base)
		}
		for _, constraint := range []string{"integer", "signedInteger", "unsignedInteger", "number", "floating"} {
			if satisfiesTypeParameterConstraint(less, e, constraint) {
				t.Fatal("enum acquired numeric operators", base, constraint)
			}
		}
		word := Expression{Op: "constant", Type: base, Value: "0"}
		value := Expression{Op: "enum-from-value", Type: e, Arguments: []Expression{word}}
		call := ownedCall("less", TypeBool, value, value)
		call.TypeArguments = []Type{e}
		m := Module{Version: Version, Name: "enum_ordering", Memory: MemoryHosted, Entry: "entry", Functions: []Function{less, {Name: "Entry", Symbol: "entry", ExportC: true, Result: TypeBool, Body: []Statement{ownedReturn(call)}}}}
		data, _, err := Encode(m)
		if err != nil {
			t.Fatal(err)
		}
		n, err := Decode(data)
		if err != nil {
			t.Fatal(err)
		}
		again, _, err := Encode(n)
		if err != nil || !bytes.Equal(data, again) {
			t.Fatal("unstable enum ordering transport", err)
		}
		cpp, err := EmitCPP(n)
		if err != nil || !strings.Contains(string(cpp), "std::is_same_v<T, api::Mode>") || !strings.Contains(string(cpp), "kir_enum_builtin_comparisons<api::Mode>") || strings.Contains(string(cppOrderedConstraint(n)), "is_enum_v") {
			t.Fatal("ordered concept lost its checked enum set or guards", err)
		}
		if _, err = EmitGo(n, "enum_ordering"); err == nil {
			t.Fatal("native enum ordering exposed to retained Go")
		}
		for _, array := range []Type{ArrayType(0, e), DynamicArrayType(e)} {
			op := "array-sorted"
			if isDynamicArray(array) {
				op = "dynamic-sorted"
			}
			operation := Expression{Op: op, Type: array, Arguments: []Expression{ownedVar("xs", array)}}
			var err error
			if isDynamicArray(array) {
				err = validateDynamicCollection(operation)
			} else {
				err = validateArraySort(operation)
			}
			if err != nil {
				t.Fatal("enum default sort", base, err)
			}
		}
		for _, array := range []Type{ArrayType(0, TypeI64), DynamicArrayType(TypeI64)} {
			operation := Expression{Op: "array-toSortedBy", Type: array, Arguments: []Expression{ownedVar("xs", array), {Op: "function-ref", Type: FunctionType([]Type{TypeI64}, e), Target: "key"}}}
			if err := validateArrayAlgorithm(operation); err != nil {
				t.Fatal("enum projection key", base, err)
			}
		}
	}
	for _, typ := range []Type{TypeF32, TypeF64, ParameterType("T"), ArrayType(1, TypeI64), OwnedScalarType(TypeI64), RecordType([]RecordField{{"n", TypeI64}})} {
		if totalOrderValueType(less, typ) {
			t.Fatal("non-total key accepted", typ)
		}
	}
}
