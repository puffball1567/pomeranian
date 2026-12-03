package kir

import (
	"strings"
	"testing"
)

func TestBitCastContract(t *testing.T) {
	for _, typ := range []Type{TypeI8, TypeU16, TypeI32, TypeU64} {
		input := Expression{Op: "constant", Type: typ, Value: "1"}
		e := Expression{Op: "bit-cast", Type: ArrayType(bitCastWidth(typ), TypeU8), Arguments: []Expression{input}}
		back := Expression{Op: "bit-cast", Type: typ, Arguments: []Expression{e}}
		m := testRecordModule()
		m.Functions = []Function{{Name: "result", Symbol: "result", Result: typ, ExportC: true, Body: []Statement{ownedReturn(back)}}}
		out, err := EmitCPP(m)
		if err != nil || !strings.Contains(string(out), "std::bit_cast<std::array") {
			t.Fatalf("bit cast: %v", err)
		}
		if _, err := EmitGo(m, "sample"); err == nil {
			t.Fatal("Go accepted native bit cast")
		}
		e.Type = TypeBool
		if validateBitCast(e) == nil {
			t.Fatal("bool bit cast")
		}
		e.Type = ArrayType(3, TypeU8)
		if validateBitCast(e) == nil {
			t.Fatal("invalid byte width")
		}
		e.Type = typ
		e.Name = "injected"
		if validateBitCast(e) == nil {
			t.Fatal("unrelated metadata")
		}
	}
}
