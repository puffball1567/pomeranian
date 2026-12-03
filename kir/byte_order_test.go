package kir

import "testing"

func TestByteOrderContract(t *testing.T) {
	for _, typ := range []Type{TypeI8, TypeU8, TypeI16, TypeU16, TypeI32, TypeU32, TypeI64, TypeU64} {
		for _, order := range []string{"le", "be"} {
			e := Expression{Op: "bytes-encode-" + order, Type: ArrayType(bitCastWidth(typ), TypeU8), Arguments: []Expression{{Op: "constant", Type: typ, Value: "1"}}}
			back := Expression{Op: "bytes-decode-" + order, Type: typ, Arguments: []Expression{e}}
			m := testRecordModule()
			m.Functions = []Function{{Name: "result", Symbol: "result", Result: typ, ExportC: true, Body: []Statement{ownedReturn(back)}}}
			if _, err := EmitCPP(m); err != nil {
				t.Fatal(err)
			}
			if _, err := EmitGo(m, "sample"); err == nil {
				t.Fatal("Go accepted byte-order operation")
			}
			e.Type = ArrayType(3, TypeU8)
			if validateByteOrder(e) == nil {
				t.Fatal("wrong size accepted")
			}
			back.Type = TypeBool
			if validateByteOrder(back) == nil {
				t.Fatal("bool accepted")
			}
		}
	}
}
