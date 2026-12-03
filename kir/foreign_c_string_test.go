package kir

import (
	"bytes"
	"testing"
)

func TestForeignCStringContract(t *testing.T) {
	m := stringViewModule()
	m.Functions[1].ForeignCPP.ParameterPassing[0] = "c-string"
	data, summary, err := Encode(m)
	if err != nil {
		t.Fatal(err)
	}
	decoded, err := Decode(data)
	if err != nil {
		t.Fatal(err)
	}
	again, other, err := Encode(decoded)
	if err != nil || !bytes.Equal(data, again) || summary != other {
		t.Fatal("C string contract lost")
	}
	cpp, err := EmitCPP(decoded)
	if err != nil {
		t.Fatal(err)
	}
	for _, part := range []string{"(*)(const char*, std::int8_t) noexcept", "if (p0.find('\\0') != std::string::npos) kir_trap();\n  return kir_target(p0.c_str(), p1);"} {
		if !bytes.Contains(cpp, []byte(part)) {
			t.Fatalf("missing %s", part)
		}
	}
	for _, edit := range []func(*Function){
		func(f *Function) { f.ForeignCPP.NoEscape = false },
		func(f *Function) { f.Parameters[0].Type = TypeU8 },
		func(f *Function) { f.Parameters[0].Type = ArrayType(2, TypeString) },
	} {
		bad := m
		bad.Functions = append([]Function(nil), m.Functions...)
		f := bad.Functions[1]
		contract := *f.ForeignCPP
		f.ForeignCPP = &contract
		f.Parameters = append([]Value(nil), f.Parameters...)
		edit(&f)
		bad.Functions[1] = f
		if err := Validate(bad); err == nil {
			t.Fatal("invalid C string boundary")
		}
	}
}

func TestForeignCStringTrapEffects(t *testing.T) {
	m := stringViewModule()
	f := &m.Functions[1]
	f.ForeignCPP.ParameterPassing[0] = "c-string"
	f.ForeignCPP.Effects = "pure"
	target := f.Symbol
	m.Functions = append(m.Functions, Function{Name: "helper", Symbol: "helper", Result: TypeI8, Body: []Statement{ownedReturn(ownedCall(target, TypeI8, Expression{Op: "string-literal", Type: TypeString, Value: "61"}, Expression{Op: "constant", Type: TypeI8, Value: "0"}))}})
	effects := foreignStatefulFunctions(functionMap(m))
	if !effects[target] || !effects["helper"] {
		t.Fatal("pure native contract hid a wrapper trap")
	}
}
