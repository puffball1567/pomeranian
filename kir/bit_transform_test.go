package kir

import (
	"strings"
	"testing"
)

func TestBitTransformContract(t *testing.T) {
	for _, op := range []string{"rotateLeft", "rotateRight", "reverseBits", "reverseBytes"} {
		for _, typ := range []Type{TypeU8, TypeU16, TypeU32, TypeU64} {
			e := Expression{Op: "bit-transform", Operator: op, Type: typ, Arguments: []Expression{{Op: "constant", Type: typ, Value: "1"}}}
			if op == "rotateLeft" || op == "rotateRight" {
				e.Arguments = append(e.Arguments, Expression{Op: "constant", Type: TypeI64, Value: "-9223372036854775808"})
			}
			m := testRecordModule()
			m.Functions = []Function{{Name: "result", Symbol: "result", Result: typ, ExportC: true, Body: []Statement{{Op: "return", Value: &e}}}}
			if err := Validate(m); err != nil {
				t.Fatal(err)
			}
			out, err := EmitCPP(m)
			if err != nil || !strings.Contains(string(out), "kir_bits_value") {
				t.Fatalf("emit: %v", err)
			}
			if _, err := EmitGo(m, "sample"); err == nil {
				t.Fatal("unsupported backend accepted")
			}
			e.Type = TypeI64
			if validateBitTransform(e) == nil {
				t.Fatal("signed result accepted")
			}
			e.Type = typ
			e.Arguments[0].Type = TypeI64
			if validateBitTransform(e) == nil {
				t.Fatal("operand width mismatch accepted")
			}
			e.Arguments = nil
			if validateBitTransform(e) == nil {
				t.Fatal("missing argument accepted")
			}
		}
	}
	if validateBitTransform(Expression{Operator: "unknown"}) == nil {
		t.Fatal("unknown operation accepted")
	}
}
