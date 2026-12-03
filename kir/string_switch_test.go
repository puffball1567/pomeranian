package kir

import "testing"

func TestStringSwitchContract(t *testing.T) {
	literal := Expression{Op: "string-literal", Type: TypeString, Value: "6100ff"}
	value := Expression{Op: "constant", Type: TypeI64, Value: "1"}
	m := testRecordModule()
	m.Memory = MemoryHosted
	s := Statement{Op: "switch", Value: &literal, Cases: []SwitchCase{
		{Values: []Expression{literal}, Body: []Statement{ownedReturn(value)}},
		{Default: true, Body: []Statement{ownedReturn(value)}},
	}}
	m.Functions[0].Body = []Statement{s}
	if _, err := EmitCPP(m); err != nil {
		t.Fatal(err)
	}
	if _, err := EmitGo(m, "sample"); err == nil {
		t.Fatal("Go accepted string switch")
	}
	m.Memory = ""
	if Validate(m) == nil {
		t.Fatal("implicit hosted string switch")
	}
	m.Memory = MemoryHosted
	m.Functions[0].Body[0].Cases[0].Values = append([]Expression{literal}, literal)
	if Validate(m) == nil {
		t.Fatal("duplicate string labels accepted")
	}
	m.Functions[0].Body[0].Cases[0].Values = []Expression{effectBool(true)}
	if Validate(m) == nil {
		t.Fatal("mixed case types accepted")
	}
}
