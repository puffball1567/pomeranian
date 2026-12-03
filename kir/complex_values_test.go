package kir

import (
	"strings"
	"testing"
)

func complexTestModule(typ Type, value Expression) Module {
	zero := Expression{Op: "constant", Type: TypeI64, Value: "0"}
	return Module{Version: Version, Name: "complex", Entry: "result", Functions: []Function{
		{Name: "Calculate", Symbol: "calculate", Result: typ, Body: []Statement{{Op: "return", Value: &value}}},
		{Name: "Result", Symbol: "result", Result: TypeI64, ExportC: true, Body: []Statement{{Op: "return", Value: &zero}}},
	}}
}

func TestComplexValuesValidationAndEmission(t *testing.T) {
	for _, typ := range []Type{TypeC64, TypeC128} {
		component := complexComponent(typ)
		v := Expression{Op: "complex-new", Type: typ, Arguments: []Expression{
			{Op: "constant", Type: component, Value: "-0.0"}, {Op: "constant", Type: component, Value: "1.25"},
		}}
		for _, op := range []string{"+", "-", "*", "/", "==", "!="} {
			e := Expression{Op: "binary", Type: typ, Operator: op, Arguments: []Expression{v, v}}
			if op == "==" || op == "!=" {
				e.Type = TypeBool
			}
			m := complexTestModule(e.Type, e)
			if err := Validate(m); err != nil {
				t.Fatal(typ, op, err)
			}
			cpp, err := EmitCPP(m)
			if err != nil || !strings.Contains(string(cpp), "struct kir_complex") || !strings.Contains(string(cpp), "IEEE binary32/binary64") {
				t.Fatal("complex emission", err)
			}
			data, _, err := Encode(m)
			if err != nil {
				t.Fatal(err)
			}
			if _, err := Decode(data); err != nil {
				t.Fatal(err)
			}
			if _, err := EmitGo(m, "sample"); err == nil {
				t.Fatal("retained Go backend accepted complex KIR")
			}
		}
		for _, op := range []string{"complex-real", "complex-imag"} {
			e := Expression{Op: op, Type: component, Arguments: []Expression{v}}
			if err := Validate(complexTestModule(component, e)); err != nil {
				t.Fatal(err)
			}
		}
		for _, op := range []string{"+", "-"} {
			e := Expression{Op: "unary", Operator: op, Type: typ, Arguments: []Expression{v}}
			if err := Validate(complexTestModule(typ, e)); err != nil {
				t.Fatal(err)
			}
		}
		if !genericComparableType(typ) || foreignValueType(typ) || libraryValue(typ) || layoutValueType(typ) || convertible(TypeF64, typ) {
			t.Fatal("complex profile leaked into an undefined boundary")
		}
		shapes := []Type{typ, ArrayType(2, typ), RecordType([]RecordField{{"value", typ}}), FunctionType([]Type{typ}, typ)}
		for _, shape := range shapes {
			if !typeUses(shape, isComplex) || !typeUsesFloating(shape) || !validFunctionType(shape, nil) {
				t.Fatal("lost nested complex type", shape)
			}
		}
	}
}

func TestComplexValuesRejections(t *testing.T) {
	f := Expression{Op: "constant", Type: TypeF32, Value: "1"}
	v := Expression{Op: "complex-new", Type: TypeC64, Arguments: []Expression{f, f}}
	invalid := []Expression{
		{Op: "complex-new", Type: TypeC64},
		{Op: "complex-new", Type: TypeC64, Arguments: []Expression{f}},
		{Op: "complex-new", Type: TypeC128, Arguments: []Expression{f, f}},
		{Op: "complex-new", Type: TypeF32, Arguments: []Expression{f, f}},
		{Op: "complex-new", Type: TypeC64, Name: "unused", Arguments: []Expression{f, f}},
		{Op: "complex-real", Type: TypeF64, Arguments: []Expression{v}},
		{Op: "complex-imag", Type: TypeF32, Arguments: []Expression{f}},
		{Op: "complex-real", Type: TypeF32, Arguments: []Expression{v, v}},
		{Op: "constant", Type: TypeC64, Value: "1+2i"},
	}
	for _, op := range []string{"<", "<=", ">", ">=", "%", "&", "|", "^", "<<", ">>", "&&"} {
		result := TypeC64
		if op == "<" || op == "<=" || op == ">" || op == ">=" || op == "&&" {
			result = TypeBool
		}
		invalid = append(invalid, Expression{Op: "binary", Operator: op, Type: result, Arguments: []Expression{v, v}})
	}
	for i, e := range invalid {
		if err := Validate(complexTestModule(e.Type, e)); err == nil {
			t.Fatalf("accepted malformed complex expression %d", i)
		}
	}
	m := complexTestModule(TypeC64, v)
	m.Functions[0].ExportC = true
	if err := Validate(m); err == nil {
		t.Fatal("complex C ABI accepted")
	}
	m = complexTestModule(TypeC64, v)
	m.Functions[0].Parameters = []Value{{Name: "argument", Type: TypeC64}}
	m.Functions[0].Result = TypeF32
	m.Functions[0].ExportC = true
	component := Expression{Op: "complex-real", Type: TypeF32, Arguments: []Expression{v}}
	m.Functions[0].Body = []Statement{{Op: "return", Value: &component}}
	if err := Validate(m); err == nil {
		t.Fatal("complex C ABI parameter accepted")
	}
	for _, typ := range []Type{DynamicArrayType(TypeC64), MapType(TypeString, TypeC128), OwnedScalarType(TypeC64)} {
		if validFunctionType(typ, nil) {
			t.Fatal("unsupported complex owner storage", typ)
		}
	}
	if !moduleUsesType(Module{Functions: []Function{{Body: []Statement{{Op: "block", Body: []Statement{{Type: ArrayType(0, TypeC64)}}}}}}}, isComplex) {
		t.Fatal("unused nested declaration must still activate the complex profile")
	}
}
