package kir

import "testing"

func TestStringBytesContract(t *testing.T) {
	for _, n := range []uint64{0, 1, 4096} {
		array := ArrayType(n, TypeU8)
		for _, e := range []Expression{
			{Op: "string-from-bytes", Type: TypeString, Arguments: []Expression{{Type: array}}},
			{Op: "string-to-bytes", Type: array, Arguments: []Expression{{Type: TypeString}}},
		} {
			if err := validateStringExpression(e); err != nil {
				t.Fatal(err)
			}
			bad := e
			bad.Operator = "+"
			if validateStringExpression(bad) == nil {
				t.Fatal("accepted metadata")
			}
		}
	}
	for _, e := range []Expression{
		{Op: "string-from-bytes", Type: TypeString},
		{Op: "string-to-bytes", Type: ArrayType(4097, TypeU8), Arguments: []Expression{{Type: TypeString}}},
		{Op: "string-from-bytes", Type: TypeString, Arguments: []Expression{{Type: ArrayType(1, TypeI8)}}},
		{Op: "string-to-bytes", Type: ArrayType(1, TypeU8), Arguments: []Expression{{Type: TypeI64}}},
	} {
		if validateStringExpression(e) == nil {
			t.Fatal("accepted invalid conversion")
		}
	}
}

func TestDynamicStringBytesContract(t *testing.T) {
	array := DynamicArrayType(TypeU8)
	for _, e := range []Expression{
		{Op: "string-from-bytes", Type: TypeString, Arguments: []Expression{{Type: array}}},
		{Op: "string-to-bytes", Type: array, Arguments: []Expression{{Type: TypeString}}},
	} {
		if err := validateStringExpression(e); err != nil {
			t.Fatal(err)
		}
		for _, invalid := range []Type{DynamicArrayType(TypeI8), DynamicArrayType(TypeBool), DynamicArrayType(DynamicArrayType(TypeU8)), ArrayType(4097, TypeU8), TypeString} {
			bad := e
			bad.Arguments = append([]Expression(nil), e.Arguments...)
			if e.Op == "string-from-bytes" {
				bad.Arguments[0].Type = invalid
			} else {
				bad.Type = invalid
			}
			if validateStringExpression(bad) == nil {
				t.Fatal("invalid byte storage accepted", invalid)
			}
		}
		for _, bad := range []Expression{
			{Op: e.Op, Type: e.Type, Arguments: e.Arguments, Value: "00"},
			{Op: e.Op, Type: e.Type, Arguments: e.Arguments, Name: "extra"},
			{Op: e.Op, Type: e.Type, Arguments: e.Arguments, TypeArguments: []Type{TypeU8}},
			{Op: e.Op, Type: e.Type, Arguments: append(append([]Expression(nil), e.Arguments...), e.Arguments[0])},
		} {
			if validateStringExpression(bad) == nil {
				t.Fatal("invalid byte metadata accepted")
			}
		}
	}
}

func TestDynamicStringBytesProfiles(t *testing.T) {
	text := Expression{Op: "string-literal", Type: TypeString, Value: "00ff80"}
	encoded := Expression{Op: "string-to-bytes", Type: DynamicArrayType(TypeU8), Arguments: []Expression{text}}
	decoded := Expression{Op: "string-from-bytes", Type: TypeString, Arguments: []Expression{encoded}}
	length := Expression{Op: "string-len", Type: TypeI64, Arguments: []Expression{decoded}}
	m := Module{Version: Version, Name: "bytes", Entry: "result", Memory: MemoryHosted, Functions: []Function{{Name: "Result", Symbol: "result", ExportC: true, Result: TypeI64, Body: []Statement{ownedReturn(length)}}}}
	data, _, err := Encode(m)
	if err != nil {
		t.Fatal(err)
	}
	round, err := Decode(data)
	if err != nil {
		t.Fatal(err)
	}
	if _, err = EmitCPP(round); err != nil {
		t.Fatal(err)
	}
	if _, err = EmitGo(round, "sample"); err == nil {
		t.Fatal("Go accepted owning byte storage")
	}
	m.Memory = ""
	if Validate(m) == nil {
		t.Fatal("dynamic bytes bypassed hosted policy")
	}
	m.Memory = MemoryHosted
	m.Functions[0].Result = encoded.Type
	m.Functions[0].Body = []Statement{ownedReturn(encoded)}
	if Validate(m) == nil {
		t.Fatal("owning byte storage escaped scalar C ABI")
	}
}
