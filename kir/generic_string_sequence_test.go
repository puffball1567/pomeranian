package kir

import "testing"

func TestGenericStringValueSequencing(t *testing.T) {
	left := Expression{Op: "string-literal", Type: TypeString, Value: "61"}
	right := Expression{Op: "string-literal", Type: TypeString, Value: "62"}
	call := Expression{Op: "call", Type: TypeBool, Target: "equal", TypeArguments: []Type{TypeString}, Arguments: []Expression{left, right}}
	for _, generic := range []bool{false, true} {
		if !checkedSequenceArgument(call, false, generic) {
			t.Fatal("owning value-string specialization rejected", generic)
		}
	}
	choice := selectValue(call, effectConstant(1), effectConstant(0))
	if err := validateSelect(choice); err != nil {
		t.Fatal(err)
	}
	parameter := ParameterType("T")
	m := Module{Version: Version, Name: "string_sequence", Memory: MemoryHosted, Entry: "entry", Functions: []Function{
		{Name: "Equal", Symbol: "equal", TypeParameters: []TypeParameter{{Name: "T", Constraint: "comparable"}}, Parameters: []Value{{Name: "left", Type: parameter}, {Name: "right", Type: parameter}}, Result: TypeBool, Body: []Statement{ownedReturn(effectBinary("==", TypeBool, ownedVar("left", parameter), ownedVar("right", parameter)))}},
		{Name: "Entry", Symbol: "entry", ExportC: true, Result: TypeU32, Body: []Statement{ownedReturn(choice)}},
	}}
	encoded, _, err := Encode(m)
	if err != nil {
		t.Fatal(err)
	}
	decoded, err := Decode(encoded)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := EmitCPP(decoded); err != nil {
		t.Fatal(err)
	}
	for _, typ := range []Type{OwnedScalarType(TypeI64), ScalarRefType(TypeI64), SharedBoxType(TypeI64), WeakBoxType(TypeI64), TaskType(TypeI64), BoundedBoxType(TypeI64)} {
		bad := call
		bad.TypeArguments = []Type{typ}
		if checkedSequenceArgument(bad, false, true) {
			t.Fatal("value-string support relaxed unrelated specialization guard", typ)
		}
	}
	unknown := call
	unknown.TypeArguments = []Type{parameter}
	if scalarSequenceArgument(unknown) || cppValueSequenceArgument(unknown) {
		t.Fatal("string specialization relaxed unknown generic staging")
	}
}
