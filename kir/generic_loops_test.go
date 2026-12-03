package kir

import (
	"strings"
	"testing"
)

func TestGenericLoopConstraintSafety(t *testing.T) {
	parameter := ParameterType("T")
	for _, constraint := range []string{"integer", "signedInteger", "unsignedInteger", "comparable", "any"} {
		f := Function{TypeParameters: []TypeParameter{{Name: "T", Constraint: constraint}}}
		for _, typ := range []Type{parameter, ArrayType(2, parameter), DynamicArrayType(parameter), RecordType([]RecordField{{Name: "value", Type: parameter}})} {
			if got := scalarLoopValueType(f, typ); got != (constraint != "any") {
				t.Fatalf("%s %s: %v", constraint, typ, got)
			}
		}
	}
	if scalarLoopValueType(Function{}, parameter) {
		t.Fatal("undeclared parameter accepted")
	}
	for _, wrapped := range []Type{
		ArrayType(0, parameter),
		ArrayType(2, RecordType([]RecordField{{Name: "value", Type: parameter}})),
	} {
		if scalarLoopValueType(Function{TypeParameters: []TypeParameter{{Name: "T", Constraint: "any"}}}, wrapped) {
			t.Fatal("storage hid an unconstrained parameter", wrapped)
		}
	}
	for _, element := range []Type{TypeBool, TypeI8, TypeI16, TypeI32, TypeI64, TypeU8, TypeU16, TypeU32, TypeU64, TypeF32, TypeF64, TypeString} {
		if !genericComparableType(element) || !scalarLoopValueType(Function{}, element) {
			t.Fatal("copyable family rejected", element)
		}
	}
	for _, typ := range []Type{OwnedScalarType(TypeI64), ScalarRefType(TypeI64), SharedBoxType(TypeI64), WeakBoxType(TypeI64), TaskType(TypeI64), BoundedBoxType(TypeI64), RecordType([]RecordField{{Name: "owner", Type: OwnedScalarType(TypeI64)}})} {
		if genericComparableType(typ) || scalarLoopValueType(Function{}, typ) {
			t.Fatal("unsafe loop/constraint payload accepted", typ)
		}
	}
	// The context-free entry point must not infer safety from an unknown T.
	value := ownedVar("value", parameter)
	loop := Statement{Op: "while", Condition: ptrExpression(effectBool(false)), Body: []Statement{voidDiscard(value)}}
	if err := validateScalarLoop(loop); err == nil {
		t.Fatal("context-free guard admitted T")
	}
	for _, constraint := range []string{"integer", "signedInteger", "unsignedInteger", "comparable"} {
		if err := validateFunctionScalarLoop(Function{TypeParameters: []TypeParameter{{Name: "T", Constraint: constraint}}}, loop); err != nil {
			t.Fatal(constraint, err)
		}
	}
}

func TestGenericLoopModuleTransport(t *testing.T) {
	parameter := ParameterType("T")
	array := DynamicArrayType(parameter)
	values := ownedVar("values", array)
	read := Expression{Op: "dynamic-read", Type: dynamicArrayResult(parameter), Arguments: []Expression{values, {Op: "constant", Type: TypeI64, Value: "0"}}}
	value := Expression{Op: "record-field", Name: "value", Type: parameter, Arguments: []Expression{read}}
	loop := Statement{Op: "while", Condition: ptrExpression(effectBool(false)), Body: []Statement{ownedDeclare("item", value)}}
	f := Function{Name: "Loop", Symbol: "loop", TypeParameters: []TypeParameter{{Name: "T", Constraint: "comparable"}}, Parameters: []Value{{Name: "values", Type: array}}, Result: TypeI64, Body: []Statement{loop, ownedReturn(Expression{Op: "constant", Type: TypeI64, Value: "0"})}}
	for _, element := range []Type{TypeBool, TypeI8, TypeI16, TypeI32, TypeI64, TypeU8, TypeU16, TypeU32, TypeU64, TypeF32, TypeF64, TypeString} {
		call := ownedCall("loop", TypeI64, Expression{Op: "dynamic-new", Type: DynamicArrayType(element)})
		call.TypeArguments = []Type{element}
		m := Module{Version: Version, Name: "generic_loops", Memory: MemoryHosted, Entry: "entry", Functions: []Function{f, {Name: "Entry", Symbol: "entry", ExportC: true, Result: TypeI64, Body: []Statement{ownedReturn(call)}}}}
		encoded, _, err := Encode(m)
		if err != nil {
			t.Fatal(element, err)
		}
		decoded, err := Decode(encoded)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := EmitCPP(decoded); err != nil {
			t.Fatal(err)
		}
		m.Functions[0].TypeParameters = []TypeParameter{{Name: "T", Constraint: "any"}}
		if err := Validate(m); err == nil || !strings.Contains(err.Error(), "ownership backedges") {
			t.Fatal("unconstrained loop accepted", err)
		}
	}
}

func TestComparableStringValueShapes(t *testing.T) {
	for _, typ := range []Type{TypeString, ArrayType(2, TypeString), ArrayType(0, TypeString), RecordType([]RecordField{{Name: "text", Type: TypeString}})} {
		if !genericComparableType(typ) {
			t.Fatal("owning string value is not comparable", typ)
		}
	}
	for _, typ := range []Type{DynamicArrayType(TypeString), MapType(TypeString, TypeString), FunctionType(nil, TypeString)} {
		if genericComparableType(typ) {
			t.Fatal("noncomparable storage admitted", typ)
		}
	}
}
