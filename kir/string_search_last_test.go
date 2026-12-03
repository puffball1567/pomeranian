package kir

import "testing"

func TestStringSearchLastContract(t *testing.T) {
	literal := Expression{Op: "string-literal", Type: TypeString, Value: "ff"}
	e := Expression{Op: "string-find-last", Type: TypeI64, Arguments: []Expression{literal, literal}}
	m := testRecordModule()
	m.Memory = MemoryHosted
	m.Functions[0].Body = []Statement{ownedReturn(e)}
	if _, err := EmitCPP(m); err != nil {
		t.Fatal(err)
	}
	m.Memory = ""
	if Validate(m) == nil {
		t.Fatal("implicit hosted memory")
	}
	for _, bad := range []Expression{
		{Op: e.Op, Type: TypeBool, Arguments: e.Arguments},
		{Op: e.Op, Type: TypeI64, Arguments: []Expression{literal}},
		{Op: e.Op, Type: TypeI64, Arguments: []Expression{literal, effectConstant(1)}},
		{Op: e.Op, Type: TypeI64, Arguments: e.Arguments, Value: "unexpected"},
	} {
		if validateStringExpression(bad) == nil {
			t.Fatalf("accepted %#v", bad)
		}
	}
}
