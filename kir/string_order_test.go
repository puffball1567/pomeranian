package kir

import "testing"

func TestStringOrderContract(t *testing.T) {
	literal := Expression{Op: "string-literal", Type: TypeString, Value: "ff"}
	for _, op := range []string{"string-less", "string-less-equal", "string-greater", "string-greater-equal"} {
		e := Expression{Op: op, Type: TypeBool, Arguments: []Expression{literal, literal}}
		if err := validateStringExpression(e); err != nil {
			t.Fatal(err)
		}
		m := testRecordModule()
		m.Memory = MemoryHosted
		m.Functions[0].Result = TypeBool
		m.Functions[0].Body = []Statement{ownedReturn(e)}
		if _, err := EmitCPP(m); err != nil {
			t.Fatal(err)
		}
		m.Memory = ""
		if Validate(m) == nil {
			t.Fatal("implicit hosted policy")
		}
		for _, bad := range []Expression{
			{Op: op, Type: TypeI64, Arguments: e.Arguments},
			{Op: op, Type: TypeBool, Arguments: []Expression{literal}},
			{Op: op, Type: TypeBool, Arguments: []Expression{literal, effectBool(true)}},
			{Op: op, Type: TypeBool, Arguments: e.Arguments, Value: "unexpected"},
			{Op: op, Type: TypeBool, Arguments: e.Arguments, Operator: "<"},
		} {
			if validateStringExpression(bad) == nil {
				t.Fatalf("accepted %#v", bad)
			}
		}
	}
}
