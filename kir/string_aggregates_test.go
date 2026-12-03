package kir

import "testing"

func TestStringAggregateBoundaries(t *testing.T) {
	for _, typ := range []Type{ArrayType(0, TypeString), ArrayType(2, TypeString), RecordType([]RecordField{{"text", TypeString}}), ArrayType(1, RecordType([]RecordField{{"words", ArrayType(2, TypeString)}}))} {
		if !validFunctionType(typ, nil) {
			t.Fatalf("invalid aggregate: %s", typ)
		}
		if !typeUsesStrings(typ) || !comparableValueType(typ) {
			t.Fatal("lost hosted/equality contract")
		}
		if layoutValueType(typ) {
			t.Fatal("hosted representation exposed through layout query")
		}
	}
	if comparableValueType(RecordType([]RecordField{{"text", TypeString}, {"run", FunctionType(nil, TypeString)}})) {
		t.Fatal("function-bearing record became comparable")
	}
}
