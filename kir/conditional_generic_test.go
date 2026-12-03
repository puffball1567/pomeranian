package kir

import (
	"strings"
	"testing"
)

func TestSelectGenericCollectionCondition(t *testing.T) {
	parameter := ParameterType("T")
	array := DynamicArrayType(parameter)
	condition := Expression{Op: "dynamic-includes", Type: TypeBool, Arguments: []Expression{ownedVar("values", array), ownedVar("needle", parameter)}}
	choice := selectValue(condition, Expression{Op: "constant", Type: TypeI64, Value: "1"}, Expression{Op: "constant", Type: TypeI64, Value: "0"})
	discard := voidDiscard(Expression{Op: "dynamic-slice", Type: array, Arguments: []Expression{ownedVar("values", array)}})
	for _, element := range []Type{TypeBool, TypeI8, TypeI16, TypeI32, TypeI64, TypeU8, TypeU16, TypeU32, TypeU64, TypeF32, TypeF64, TypeString} {
		probe := ownedCall("contains", TypeI64, Expression{Op: "dynamic-new", Type: DynamicArrayType(element)}, ownedVar("needle", element))
		probe.TypeArguments = []Type{element}
		m := Module{Version: Version, Name: "generic_condition", Memory: MemoryHosted, Entry: "entry", Functions: []Function{
			{Name: "Contains", Symbol: "contains", TypeParameters: []TypeParameter{{Name: "T", Constraint: "comparable"}}, Parameters: []Value{{Name: "values", Type: array}, {Name: "needle", Type: parameter}}, Result: TypeI64, Body: []Statement{discard, ownedReturn(choice)}},
			{Name: "Probe", Symbol: "probe", Parameters: []Value{{Name: "needle", Type: element}}, Result: TypeI64, Body: []Statement{ownedReturn(probe)}},
			{Name: "Entry", Symbol: "entry", ExportC: true, Result: TypeI64, Body: []Statement{ownedReturn(Expression{Op: "constant", Type: TypeI64, Value: "0"})}},
		}}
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
		m.Functions[0].TypeParameters[0].Constraint = "any"
		if err := Validate(m); err == nil || !strings.Contains(err.Error(), "comparable") {
			t.Fatal("unbounded collection search accepted", err)
		}
		m.Functions[0].TypeParameters = nil
		if err := Validate(m); err == nil {
			t.Fatal("undeclared generic operand accepted")
		}
	}
	if scalarSequenceArgument(ownedVar("value", parameter)) || cppValueSequenceArgument(ownedVar("value", parameter)) {
		t.Fatal("generic select support relaxed unrelated sequencing checks")
	}
	genericResult := selectValue(effectBool(true), ownedVar("a", parameter), ownedVar("b", parameter))
	if err := validateSelect(genericResult); err == nil {
		t.Fatal("unmodeled generic result accepted")
	}
	call := Expression{Op: "call", Type: TypeBool, Target: "predicate", TypeArguments: []Type{parameter}, Arguments: []Expression{ownedVar("needle", parameter)}}
	choice.Arguments[0] = call
	if err := validateSelect(choice); err != nil {
		t.Fatal("generic call in concrete conditional rejected", err)
	}
	choice.Arguments[0] = effectBinary("==", TypeBool, ownedRead(ownedNew(effectConstant(1))), effectConstant(1))
	if err := validateSelect(choice); err != nil {
		t.Fatal("temporary owner guard rejected", err)
	}
	choice.Arguments[0] = call
	choice.Arguments[0].TypeArguments = []Type{OwnedScalarType(TypeI64)}
	if err := validateSelect(choice); err == nil {
		t.Fatal("owner-specialized generic guard accepted")
	}
	ownerRecord := RecordType([]RecordField{{Name: "p", Type: OwnedScalarType(TypeI64)}, {Name: "n", Type: TypeI64}})
	ownerChoice := selectValue(effectBool(true), ownedVar("a", ownerRecord), ownedVar("a", ownerRecord))
	if err := validateSelect(ownerChoice); err != nil {
		t.Fatal("whole owning-record selection rejected", err)
	}
}
