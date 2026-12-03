package kir

import (
	"bytes"
	"strings"
	"testing"
)

func TestDynamicNestedStorageAndTransport(t *testing.T) {
	p := ParameterType("T")
	packet := RecordType([]RecordField{{"items", DynamicArrayType(p)}, {"run", FunctionType([]Type{p}, p)}, {"value", p}})
	shapes := []Type{DynamicArrayType(p), packet, FunctionType([]Type{p}, p), ArrayType(2, packet), RecordType([]RecordField{{"rows", DynamicArrayType(DynamicArrayType(p))}})}
	for _, bound := range []string{"any", "comparable", "ordered", "integer", "number", "floating"} {
		for _, element := range shapes {
			typ := DynamicArrayType(element)
			if _, ok := DynamicArrayInfo(typ); !ok {
				t.Fatal("storage shape", element)
			}
			f := Function{Name: "Copy", Symbol: "copy", TypeParameters: []TypeParameter{{Name: "T", Constraint: bound}}, Parameters: []Value{{Name: "input", Type: typ}}, Result: typ, Body: []Statement{ownedReturn(ownedVar("input", typ))}}
			m := testRecordModule()
			m.Memory = MemoryHosted
			m.Functions = append(m.Functions, f)
			data, _, err := Encode(m)
			if (err == nil) != (bound != "any") {
				t.Fatal("recursive copy bound", bound, element, err)
			}
			if err != nil {
				continue
			}
			decoded, err := Decode(data)
			if err != nil {
				t.Fatal(err)
			}
			again, _, err := Encode(decoded)
			if err != nil || !bytes.Equal(data, again) {
				t.Fatal("unstable nested transport", err)
			}
			if _, err := EmitCPP(decoded); err != nil {
				t.Fatal(err)
			}
			search := Expression{Op: "dynamic-includes", Type: TypeBool, Arguments: []Expression{ownedVar("input", typ), ownedVar("needle", element)}}
			if validateDynamicCollectionForFunction(f, search) == nil {
				t.Fatal("noncomparable storage enabled search", element)
			}
			f.Body = nil
			f.Parameters = nil
			f.Result = TypeI64
			for _, body := range [][]Statement{{ownedDeclare("items", Expression{Op: "dynamic-new", Type: typ})}, {{Op: "block", Body: []Statement{ownedDeclare("items", Expression{Op: "dynamic-new", Type: typ})}}}, {ownedReturn(Expression{Op: "call", Type: TypeI64, TypeArguments: []Type{typ}})}} {
				f.Body = body
				if err := validateFunctionDynamicElements(f); err != nil {
					t.Fatal("copyable local/type argument rejected", err)
				}
				f.TypeParameters[0].Constraint = "any"
				if validateFunctionDynamicElements(f) == nil {
					t.Fatal("unproved local storage accepted")
				}
				f.TypeParameters[0].Constraint = bound
			}
		}
	}
	for _, leaf := range []Type{RecordType([]RecordField{{Name: "owner", Type: OwnedScalarType(TypeI64)}}), ScalarRefType(TypeI64), ChannelType(TypeI64), TaskType(TypeI64), MapType(TypeString, RecordType([]RecordField{{Name: "owner", Type: OwnedScalarType(TypeI64)}})), SharedBoxType(TypeI64), TypeC64} {
		for _, element := range []Type{leaf, DynamicArrayType(leaf), RecordType([]RecordField{{"value", leaf}}), FunctionType([]Type{leaf}, TypeI64)} {
			if _, ok := DynamicArrayInfo(DynamicArrayType(element)); ok {
				t.Fatal("nested capability storage", element)
			}
		}
	}
	if _, ok := DynamicArrayInfo(Type(strings.Repeat("dynamic:", 35) + "i64")); ok {
		t.Fatal("nested storage depth unbounded")
	}
}

func TestDynamicSearchComparabilityProof(t *testing.T) {
	p := ParameterType("T")
	element := RecordType([]RecordField{{"value", p}})
	typ := DynamicArrayType(element)
	for _, bound := range []string{"any", "comparable", "ordered", "integer", "number", "floating"} {
		f := Function{TypeParameters: []TypeParameter{{Name: "T", Constraint: bound}}}
		for _, op := range []string{"dynamic-index-of", "dynamic-last-index-of", "dynamic-includes"} {
			result := TypeI64
			if op == "dynamic-includes" {
				result = TypeBool
			}
			e := Expression{Op: op, Type: result, Arguments: []Expression{ownedVar("items", typ), ownedVar("needle", element)}}
			if err := validateDynamicCollectionForFunction(f, e); (err == nil) != (bound != "any") {
				t.Fatal("search proof", op, bound, err)
			}
		}
	}
}
