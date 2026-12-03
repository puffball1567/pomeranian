package kir

import (
	"bytes"
	"testing"
)

func TestGenericUpdateAndOverflowContexts(t *testing.T) {
	p := ParameterType("T")
	a, b := ownedVar("a", p), ownedVar("b", p)
	for _, constraint := range []string{"any", "comparable", "ordered", "integer", "signedInteger", "unsignedInteger", "number", "floating"} {
		f := Function{TypeParameters: []TypeParameter{{Name: "T", Constraint: constraint}}}
		integer := integerParameterConstraint(constraint)
		numeric := integer || numericParameterConstraint(constraint)
		for _, op := range []string{"+", "-", "*", "/", "%", "&", "|", "^", "<<", ">>"} {
			want := integer || numeric && (op == "+" || op == "-" || op == "*" || op == "/")
			rhs := b
			if op == "<<" || op == ">>" {
				rhs = Expression{Op: "constant", Type: TypeI64, Value: "1"}
			}
			s := Statement{Op: "array-update", Operator: op, Value: &rhs}
			if err := validateFunctionIndexedWriteValue(f, p, s); (err == nil) != want {
				t.Fatal(constraint, op, err)
			}
			if validateIndexedWriteValue(p, s) == nil {
				t.Fatal("context-free update admitted an unknown type", constraint, op)
			}
		}
		for _, op := range []string{"add", "sub", "mul"} {
			checked := Expression{Op: "checked-" + op, Type: checkedArithmeticType(p), Arguments: []Expression{a, b}}
			sat := Expression{Op: "saturating-" + op, Type: p, Arguments: []Expression{a, b}}
			if err := validateFunctionCheckedArithmetic(f, checked); (err == nil) != integer {
				t.Fatal("checked integer proof", constraint, err)
			}
			if err := validateFunctionSaturatingArithmetic(f, sat); (err == nil) != integer {
				t.Fatal("saturating integer proof", constraint, err)
			}
			if validateCheckedArithmetic(checked) == nil || validateSaturatingArithmetic(sat) == nil {
				t.Fatal("context-free overflow operation admitted T")
			}
		}
	}
	array := ArrayType(1, p)
	index := Expression{Op: "constant", Type: TypeI64, Value: "0"}
	declare := ownedDeclare("xs", Expression{Op: "array-new", Type: array, Arguments: []Expression{a}})
	update := Statement{Op: "array-update", Name: "xs", Type: array, Operator: "+", Index: &index, Value: &b}
	read := Expression{Op: "array-index", Type: p, Arguments: []Expression{ownedVar("xs", array), index}}
	f := Function{Name: "Update", Symbol: "update", TypeParameters: []TypeParameter{{Name: "T", Constraint: "number"}}, Parameters: []Value{{Name: "a", Type: p}, {Name: "b", Type: p}}, Result: p, Body: []Statement{declare, update, ownedReturn(read)}}
	checked := Expression{Op: "checked-add", Type: checkedArithmeticType(p), Arguments: []Expression{a, b}}
	checkedValue := Expression{Op: "record-field", Type: p, Name: "value", Arguments: []Expression{checked}}
	g := Function{Name: "Checked", Symbol: "checked", TypeParameters: []TypeParameter{{Name: "T", Constraint: "integer"}}, Parameters: f.Parameters, Result: p, Body: []Statement{ownedReturn(checkedValue)}}
	sat := Expression{Op: "saturating-mul", Type: p, Arguments: []Expression{a, b}}
	h := Function{Name: "Saturated", Symbol: "saturated", TypeParameters: g.TypeParameters, Parameters: f.Parameters, Result: p, Body: []Statement{ownedReturn(sat)}}
	call := ownedCall("update", TypeI64, Expression{Op: "constant", Type: TypeI64, Value: "20"}, Expression{Op: "constant", Type: TypeI64, Value: "22"})
	call.TypeArguments = []Type{TypeI64}
	m := Module{Version: Version, Name: "generic_updates", Memory: MemoryHosted, Entry: "entry", Functions: []Function{f, g, h, {Name: "Entry", Symbol: "entry", ExportC: true, Result: TypeI64, Body: []Statement{ownedReturn(call)}}}}
	data, _, err := Encode(m)
	if err != nil {
		t.Fatal(err)
	}
	decoded, err := Decode(data)
	if err != nil {
		t.Fatal(err)
	}
	again, _, err := Encode(decoded)
	if err != nil || !bytes.Equal(data, again) {
		t.Fatal("unstable constrained-update KIR", err)
	}
	if _, err := EmitCPP(decoded); err != nil {
		t.Fatal(err)
	}
	if _, err := EmitGo(decoded, "genericupdates"); err == nil {
		t.Fatal("native checked/saturating intrinsics exposed through retained Go emission")
	}
	for _, constraint := range []string{"any", "comparable", "ordered"} {
		bad := decoded
		bad.Functions = append([]Function(nil), decoded.Functions...)
		bad.Functions[0].TypeParameters = []TypeParameter{{Name: "T", Constraint: constraint}}
		if err := Validate(bad); err == nil {
			t.Fatal("unchecked generic mutation admitted", constraint)
		}
	}
}
