package kir

import (
	"bytes"
	"strings"
	"testing"
)

func TestDynamicArrayFlatContractAndTransport(t *testing.T) {
	packet := RecordType([]RecordField{{"items", DynamicArrayType(TypeString)}, {"run", FunctionType([]Type{TypeString}, TypeString)}})
	for _, element := range []Type{TypeI8, TypeU64, TypeBool, TypeF32, TypeF64, TypeString, ArrayType(2, TypeString), DynamicArrayType(TypeI64), packet, FunctionType([]Type{TypeI64}, TypeI64)} {
		for _, input := range []Type{DynamicArrayType(DynamicArrayType(element)), DynamicArrayType(ArrayType(2, element)), DynamicArrayType(ArrayType(0, element)), ArrayType(2, DynamicArrayType(element)), ArrayType(0, DynamicArrayType(element))} {
			e := Expression{Op: "array-flat", Type: DynamicArrayType(element), Arguments: []Expression{ownedVar("input", input)}}
			f := Function{Name: "Flatten", Symbol: "flatten", Parameters: []Value{{Name: "input", Type: input}}, Result: e.Type, Body: []Statement{ownedReturn(e)}}
			m := testRecordModule()
			m.Memory = MemoryHosted
			m.Functions = append(m.Functions, f)
			data, _, err := Encode(m)
			if err != nil {
				t.Fatal(element, input, err)
			}
			decoded, err := Decode(data)
			if err != nil {
				t.Fatal(err)
			}
			again, _, err := Encode(decoded)
			if err != nil || !bytes.Equal(data, again) {
				t.Fatal("unstable mixed flat transport", err)
			}
			cpp, err := EmitCPP(decoded)
			if err != nil || !strings.Contains(string(cpp), "kir_flat_result.insert(") {
				t.Fatal("missing owning lowering", err)
			}
			if _, err := EmitGo(decoded, "sample"); err == nil {
				t.Fatal("retained Go admitted owning flattening")
			}
			decoded.Memory = ""
			if Validate(decoded) == nil {
				t.Fatal("owning flat escaped hosted profile")
			}
			code := emitCPPArrayFlat(e, "input()")
			if strings.Count(code, "input()") != 1 || strings.Contains(code, ".reserve(") || strings.Contains(code, "kir_flat_result{}") {
				t.Fatal("snapshot/allocation contract", code)
			}
			for _, mutate := range []func(*Expression){func(e *Expression) { e.Arguments = nil }, func(e *Expression) { e.Type = ArrayType(1, element) }, func(e *Expression) { e.Name = "extra" }, func(e *Expression) { e.Value = "1" }, func(e *Expression) { e.Fields = []string{"x"} }, func(e *Expression) { e.TypeArguments = []Type{element} }, func(e *Expression) { e.Arguments[0].Type = ArrayType(4097, DynamicArrayType(element)) }, func(e *Expression) { e.Arguments[0].Type = DynamicArrayType(ArrayType(4097, element)) }} {
				bad := e
				bad.Arguments = append([]Expression(nil), e.Arguments...)
				mutate(&bad)
				if validateArrayFlat(bad) == nil {
					t.Fatal("invalid mixed flat accepted", bad)
				}
			}
		}
	}
}
func TestDynamicArrayFlatGenericProof(t *testing.T) {
	p := ParameterType("T")
	for _, bound := range []string{"any", "comparable", "ordered", "integer", "number", "floating"} {
		for _, input := range []Type{DynamicArrayType(DynamicArrayType(p)), DynamicArrayType(ArrayType(2, p)), ArrayType(0, DynamicArrayType(p))} {
			e := Expression{Op: "array-flat", Type: DynamicArrayType(p), Arguments: []Expression{ownedVar("input", input)}}
			f := Function{Name: "Flatten", Symbol: "flatten", TypeParameters: []TypeParameter{{Name: "T", Constraint: bound}}, Parameters: []Value{{Name: "input", Type: input}}, Result: e.Type, Body: []Statement{ownedReturn(e)}}
			if err := validateArrayFlatForFunction(f, e); (err == nil) != (bound != "any") {
				t.Fatal("copy bound", bound, err)
			}
			m := testRecordModule()
			m.Memory = MemoryHosted
			m.Functions = append(m.Functions, f)
			if _, _, err := Encode(m); (err == nil) != (bound != "any") {
				t.Fatal("universal module proof", bound, err)
			}
		}
	}
	for _, leaf := range []Type{OwnedScalarType(TypeI64), ScalarRefType(TypeI64), MapType(TypeString, OwnedScalarType(TypeI64)), ChannelType(TypeI64), TaskType(TypeI64), TypeC64} {
		e := Expression{Op: "array-flat", Type: DynamicArrayType(leaf), Arguments: []Expression{{Type: DynamicArrayType(DynamicArrayType(leaf))}}}
		if validateArrayFlat(e) == nil {
			t.Fatal("capability flattened", leaf)
		}
	}
}
