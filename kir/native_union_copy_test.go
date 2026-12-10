package kir

import (
	"strings"
	"testing"
)

func TestNativeUnionCopyProofAtEachBranch(t *testing.T) {
	const payload = Type(`native-union:align=64,0,0:[{"name":"time","type":"u64"},{"name":"code","type":"i16"}]`)
	source := Expression{Op: "variable", Name: "source", Type: payload}
	short := Expression{Op: "constant", Type: TypeI16, Value: "-7"}
	wide := Expression{Op: "constant", Type: TypeU64, Value: "42"}
	copySite := []Statement{{Op: "assign", Name: "destination", Type: payload, Value: &source}}
	write := func(member string, value Expression) Statement {
		return Statement{Op: "discard", Value: &Expression{Op: "native-union-write", Type: TypeVoid,
			Name: member, Arguments: []Expression{source, value}}}
	}
	body := []Statement{
		{Op: "declare", Name: source.Name, Type: payload},
		{Op: "declare", Name: "destination", Type: payload},
		{Op: "if", Condition: &Expression{Op: "constant", Type: TypeBool, Value: "true"},
			Then: []Statement{write("code", short), {Op: "block", Body: copySite}},
			Else: []Statement{write("time", wide), {Op: "block", Body: copySite}}},
		ownedReturn(wide),
	}
	module := Module{Version: Version, Name: "copy", Entry: "result", Functions: []Function{{
		Name: "result", Symbol: "result", Result: TypeU64, ExportC: true, Body: body,
	}}}
	cpp, err := EmitCPP(module)
	if err != nil {
		t.Fatal(err)
	}
	for _, expected := range []string{"l1.code = l0.code;", "l1.time = l0.time;"} {
		if !strings.Contains(string(cpp), expected) {
			t.Fatalf("incorrect branch proof, missing %s", expected)
		}
	}
	if copySite[0].Op != "assign" || copySite[0].Value.Op != "variable" {
		t.Fatal("native emission mutated the input KIR")
	}
}
