package kir

import "testing"

func TestConsoleWriteValidation(t *testing.T) {
	valid := Expression{Op: "console-write", Type: TypeBool, Arguments: []Expression{
		{Op: "string-literal", Type: TypeString, Value: "hello"},
		{Op: "constant", Type: TypeBool, Value: "true"},
		{Op: "constant", Type: TypeBool, Value: "false"},
	}}
	if err := validateConsoleOperation(valid); err != nil {
		t.Fatal(err)
	}
	for _, change := range []func(*Expression){
		func(e *Expression) { e.Arguments = e.Arguments[:2] },
		func(e *Expression) { e.Arguments[0].Type = TypeI64 },
		func(e *Expression) { e.Arguments[1].Type = TypeString },
		func(e *Expression) { e.Arguments[2].Type = TypeI8 },
		func(e *Expression) { e.Type = TypeI64 },
		func(e *Expression) { e.Intrinsic = "unrelated" },
	} {
		e := valid
		e.Arguments = append([]Expression(nil), valid.Arguments...)
		change(&e)
		if err := validateConsoleOperation(e); err == nil {
			t.Fatal("accepted malformed console operation", e)
		}
	}
}

func TestConsoleFlushValidation(t *testing.T) {
	flush := Expression{Op: "console-flush", Type: TypeBool, Arguments: []Expression{
		{Op: "constant", Type: TypeBool, Value: "false"},
	}}
	if err := validateConsoleOperation(flush); err != nil {
		t.Fatal(err)
	}
	bad := flush
	bad.Arguments = nil
	if validateConsoleOperation(bad) == nil {
		t.Fatal("accepted flush without a stream selector")
	}
	module := Module{Version: Version, Name: "console", Entry: "entry", Functions: []Function{
		{Name: "Entry", Symbol: "entry", Result: TypeBool, ExportC: true, Body: []Statement{{Op: "return", Value: &flush}}},
	}}
	if Validate(module) == nil {
		t.Fatal("accepted hosted I/O under the nonallocating profile")
	}
	module.Memory = MemoryHosted
	if _, err := EmitCPP(module); err != nil {
		t.Fatal(err)
	}
	if _, err := EmitGo(module, "main"); err == nil {
		t.Fatal("retained Go emitter accepted console flush")
	}
}
