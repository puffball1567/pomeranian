package kir

import (
	"bytes"
	"testing"
)

func TestForeignArrayValueContract(t *testing.T) {
	for _, mode := range []string{"array-value", "array-const-ref"} {
		m := foreignModule()
		f := &m.Functions[1]
		f.Parameters[0].Type = ArrayType(2, ArrayType(0, TypeString))
		f.Result = f.Parameters[0].Type
		f.ForeignCPP.ParameterPassing = []string{mode, "value"}
		f.ForeignCPP.ResultPassing = "array-value"
		f.ForeignCPP.NoEscape = mode == "array-const-ref"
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
			t.Fatal("array contract lost")
		}
		cpp, err := EmitCPP(decoded)
		if err != nil {
			t.Fatal(err)
		}
		if !bytes.Contains(cpp, []byte("std::array<std::array<std::string, 0>, 2>")) || !bytes.Contains(cpp, []byte("#include <string>")) {
			t.Fatal("missing managed array type")
		}
		if bytes.Contains(cpp, []byte("return kir_target(std::move(p0), p1);")) != (mode == "array-value") {
			t.Fatal("incorrect array move")
		}
		f.ForeignCPP.NoEscape = !f.ForeignCPP.NoEscape
		if err := Validate(m); err == nil {
			t.Fatal("wrong borrow contract")
		}
	}
	for _, typ := range []Type{TypeString, ArrayType(1, OwnedScalarType(TypeU8)), ArrayType(1, FunctionType(nil, TypeU8)), "array:01:string"} {
		if foreignArrayValueType(typ) {
			t.Fatal("unsupported array type accepted")
		}
	}
	m := foreignModule()
	m.Functions[1].Parameters[0].Type = ArrayType(2, TypeString)
	if err := Validate(m); err != nil {
		t.Fatal("bounded string array value rejected", err)
	}
	m = foreignModule()
	m.Functions[1].Result = ArrayType(2, TypeString)
	if err := Validate(m); err != nil {
		t.Fatal("bounded string array result rejected", err)
	}
}
