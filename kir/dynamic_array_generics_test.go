package kir

import "testing"

func TestDynamicAggregateParameterProof(t *testing.T) {
	p := ParameterType("T")
	for _, constraint := range []string{"any", "comparable", "ordered", "integer", "signedInteger", "unsignedInteger", "number", "floating"} {
		for _, element := range []Type{ArrayType(2, p), RecordType([]RecordField{{"value", p}}), RecordType([]RecordField{{"inner", RecordType([]RecordField{{"values", ArrayType(2, p)}})}})} {
			typ := DynamicArrayType(element)
			if _, ok := DynamicArrayInfo(typ); !ok {
				t.Fatal("symbolic storage shape rejected", typ)
			}
			f := Function{Name: "Copy", Symbol: "copy", TypeParameters: []TypeParameter{{Name: "T", Constraint: constraint}}, Parameters: []Value{{Name: "items", Type: typ}}, Result: typ, Body: []Statement{ownedReturn(ownedVar("items", typ))}}
			m := testRecordModule()
			m.Memory = MemoryHosted
			m.Functions = append(m.Functions, f)
			if err := Validate(InferOwnership(m)); (err == nil) != (constraint != "any") {
				t.Fatal("signature proof", constraint, err)
			}
			// Each typed location is guarded even if a signature mentions only T.
			for _, body := range [][]Statement{
				{ownedDeclare("items", Expression{Op: "dynamic-new", Type: typ}), ownedReturn(Expression{Op: "constant", Type: TypeI64, Value: "42"})},
				{{Op: "block", Body: []Statement{ownedDeclare("items", Expression{Op: "dynamic-new", Type: typ})}}, ownedReturn(Expression{Op: "constant", Type: TypeI64, Value: "42"})},
				{ownedReturn(Expression{Op: "dynamic-len", Type: TypeI64, Arguments: []Expression{{Op: "dynamic-new", Type: typ}}})},
			} {
				f.Parameters = nil
				f.Result = TypeI64
				f.Body = body
				if err := validateFunctionDynamicElements(f); (err == nil) != (constraint != "any") {
					t.Fatal("body proof", constraint, err)
				}
			}
		}
	}
	// Type arguments and callable signatures cannot hide unproved storage.
	bad := DynamicArrayType(RecordType([]RecordField{{"value", p}}))
	f := Function{TypeParameters: []TypeParameter{{Name: "T", Constraint: "any"}}, Body: []Statement{ownedReturn(Expression{Op: "call", Type: TypeI64, TypeArguments: []Type{bad}})}}
	if validateFunctionDynamicElements(f) == nil {
		t.Fatal("type argument bypass")
	}
	f.Body = nil
	f.Parameters = []Value{{Name: "callback", Type: FunctionType([]Type{bad}, TypeI64)}}
	if validateFunctionDynamicElements(f) == nil {
		t.Fatal("callable signature bypass")
	}
	for _, leaf := range []Type{OwnedScalarType(TypeI64), ScalarRefType(TypeI64), FunctionType([]Type{ChannelType(TypeI64)}, TypeI64), DynamicArrayType(MapType(TypeString, OwnedScalarType(TypeI64))), TypeC64} {
		if _, ok := DynamicArrayInfo(DynamicArrayType(RecordType([]RecordField{{"value", leaf}}))); ok {
			t.Fatal("capability storage profile widened", leaf)
		}
	}
}
