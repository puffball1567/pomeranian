package kir

import "testing"

func TestStringContract(t *testing.T) {
	literal := Expression{Op: "string-literal", Type: TypeString, Value: "6100ff"}
	m := testRecordModule()
	m.Memory = MemoryHosted
	m.Functions[0].Body = []Statement{ownedReturn(Expression{Op: "string-len", Type: TypeI64, Arguments: []Expression{literal}})}
	if _, err := EmitCPP(m); err != nil {
		t.Fatal(err)
	}
	if _, err := EmitGo(m, "sample"); err == nil {
		t.Fatal("Go accepted hosted strings")
	}
	m.Memory = ""
	if Validate(m) == nil {
		t.Fatal("implicit heap accepted")
	}
	probe := testRecordModule()
	probe.Functions[0].Body[2].Value.TypeArguments = []Type{TypeString}
	if !moduleUsesStrings(probe) || validateMemoryPolicy(probe) == nil {
		t.Fatal("string type argument escaped the memory-policy traversal")
	}
	m.Memory = MemoryHosted
	for _, value := range []string{"0", "FF", "gg"} {
		bad := literal
		bad.Value = value
		if validateStringExpression(bad) == nil {
			t.Fatal("invalid encoding accepted")
		}
	}
	for _, bad := range []Expression{
		{Op: "string-len", Type: TypeU8, Arguments: []Expression{literal}},
		{Op: "string-index", Type: TypeU8, Arguments: []Expression{literal, effectBool(true)}},
		{Op: "string-concat", Type: TypeString, Arguments: []Expression{literal, effectConstant(1)}},
	} {
		if validateStringExpression(bad) == nil {
			t.Fatal("invalid string operation accepted")
		}
	}
	m.Functions[0].Result = TypeString
	m.Functions[0].Body = []Statement{ownedReturn(literal)}
	if Validate(m) == nil {
		t.Fatal("string C ABI accepted")
	}
	if validBinary(Expression{Op: "binary", Type: TypeBool, Operator: "<", Arguments: []Expression{literal, literal}}) {
		t.Fatal("implicit string ordering accepted")
	}
}
