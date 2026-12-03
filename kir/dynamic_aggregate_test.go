package kir

import (
	"bytes"
	"strings"
	"testing"
)

func dynamicAggregateTypes() []Type {
	var types []Type
	for _, leaf := range []Type{TypeBool, TypeI8, TypeI16, TypeI32, TypeI64, TypeU8, TypeU16, TypeU32, TypeU64, TypeF32, TypeF64, TypeString} {
		types = append(types, ArrayType(2, leaf), RecordType([]RecordField{{"value", leaf}, {"text", TypeString}}))
	}
	inner := RecordType([]RecordField{{"id", TypeI64}, {"flags", ArrayType(2, TypeBool)}})
	types = append(types, RecordType([]RecordField{{"info", inner}, {"texts", ArrayType(2, TypeString)}}), ArrayType(2, inner), ArrayType(0, inner), RecordType(nil))
	return types
}

func TestDynamicAggregateValidationAndEmission(t *testing.T) {
	for _, element := range dynamicAggregateTypes() {
		typ := DynamicArrayType(element)
		if got, ok := DynamicArrayInfo(typ); !ok || got != element {
			t.Fatal("aggregate element rejected", element)
		}
		input := ownedVar("items", typ)
		item := ownedVar("item", element)
		index := Expression{Op: "constant", Type: TypeI64, Value: "-1"}
		operations := []Expression{
			{Op: "dynamic-new", Type: typ, Arguments: []Expression{item}},
			{Op: "dynamic-append", Type: typ, Arguments: []Expression{input, item}},
			{Op: "dynamic-read", Type: dynamicArrayResult(element), Arguments: []Expression{input, index}},
			{Op: "dynamic-write", Type: dynamicArrayResult(typ), Arguments: []Expression{input, index, item}},
			{Op: "dynamic-concat", Type: typ, Arguments: []Expression{input, input}},
			{Op: "dynamic-reversed", Type: typ, Arguments: []Expression{input}},
			{Op: "dynamic-slice", Type: typ, Arguments: []Expression{input, index}},
			{Op: "dynamic-splice", Type: typ, Arguments: []Expression{input, index, index, item}},
			{Op: "dynamic-pop", Type: dynamicExtractResult(element), Arguments: []Expression{input}},
			{Op: "dynamic-index-of", Type: TypeI64, Arguments: []Expression{input, item}},
		}
		var functions []Function
		for i, e := range operations {
			if e.Op == "dynamic-splice" || dynamicCollectionOperation(e.Op) {
				if err := validateDynamicCollection(e); err != nil {
					t.Fatal(element, e.Op, err)
				}
			} else if err := validateDynamicArray(e); err != nil {
				t.Fatal(element, e.Op, err)
			}
			functions = append(functions, Function{Name: "Operation" + string(rune('A'+i)), Symbol: "operation" + string(rune('a'+i)), Parameters: []Value{{Name: "items", Type: typ}, {Name: "item", Type: element}}, Result: e.Type, Body: []Statement{ownedReturn(e)}})
		}
		functions = append(functions, Function{Name: "Entry", Symbol: "entry", ExportC: true, Result: TypeI64, Body: []Statement{ownedReturn(Expression{Op: "constant", Type: TypeI64, Value: "0"})}})
		m := Module{Version: Version, Name: "aggregate", Memory: MemoryHosted, Entry: "entry", Functions: functions}
		data, _, err := Encode(m)
		if err != nil {
			t.Fatal(err)
		}
		decoded, err := Decode(data)
		if err != nil {
			t.Fatal(err)
		}
		again, _, err := Encode(decoded)
		if err != nil || !bytes.Equal(data, again) {
			t.Fatal("unstable aggregate transport", err)
		}
		if _, err = EmitCPP(decoded); err != nil {
			t.Fatal(element, err)
		}
		if _, err = EmitGo(decoded, "aggregate"); err == nil {
			t.Fatal("aggregate dynamic Array escaped retained Go")
		}
		decoded.Memory = ""
		if Validate(decoded) == nil {
			t.Fatal("aggregate dynamic Array escaped hosted memory")
		}
	}
	t.Logf("%d aggregate shapes × ten storage/collection operations", len(dynamicAggregateTypes()))
}

func TestDynamicAggregateDependencies(t *testing.T) {
	inner := RecordType([]RecordField{{"id", TypeI64}})
	outer := RecordType([]RecordField{{"inner", inner}, {"rows", ArrayType(2, TypeString)}})
	zero := Expression{Op: "constant", Type: TypeI64, Value: "0"}
	m := Module{Version: Version, Name: "dependencies", Memory: MemoryHosted, Entry: "entry", Functions: []Function{{Name: "Dead", Symbol: "dead", Parameters: []Value{{Name: "items", Type: DynamicArrayType(outer)}}, Result: TypeVoid}, {Name: "Entry", Symbol: "entry", ExportC: true, Result: TypeI64, Body: []Statement{ownedReturn(zero)}}}}
	records := moduleRecordTypes(m)
	if len(records) != 2 || records[0] != inner || records[1] != outer {
		t.Fatal("lost nested record dependency order", records)
	}
	cpp, err := EmitCPP(m)
	if err != nil || !strings.Contains(string(cpp), "#include <array>") || !strings.Contains(string(cpp), "#include <string>") {
		t.Fatal("missing aggregate element preludes", err)
	}
	m.Functions[0].Parameters[0].Type = DynamicArrayType(ArrayType(2, TypeI64))
	if !moduleUsesArrays(m) || len(moduleRecordTypes(m)) != 0 {
		t.Fatal("fixed-array element discovery depends on record side effects")
	}
	for _, wrapped := range []Type{RecordType([]RecordField{{"rows", DynamicArrayType(ArrayType(2, TypeString))}}), RecordType([]RecordField{{"callback", FunctionType([]Type{DynamicArrayType(ArrayType(2, TypeI64))}, TypeVoid)}})} {
		m.Functions[0].Parameters[0].Type = wrapped
		cpp, err = EmitCPP(m)
		if err != nil || !moduleUsesArrays(m) || !strings.Contains(string(cpp), "#include <array>") {
			t.Fatal("lost fixed-array prelude behind record/container/callback fields", wrapped, err)
		}
	}
}

func TestDynamicAggregateRejections(t *testing.T) {
	for _, element := range []Type{
		RecordType([]RecordField{{Name: "owner", Type: OwnedScalarType(TypeI64)}}), DynamicArrayType(OwnedScalarType(TypeI64)), MapType(TypeI64, OwnedScalarType(TypeI64)), FunctionType([]Type{ChannelType(TypeI64)}, TypeI64),
		ArrayType(0, DynamicArrayType(OwnedScalarType(TypeI64))), RecordType([]RecordField{{"items", DynamicArrayType(OwnedScalarType(TypeI64))}}), RecordType([]RecordField{{"table", MapType(TypeI64, OwnedScalarType(TypeI64))}}), RecordType([]RecordField{{"callback", FunctionType([]Type{ChannelType(TypeI64)}, TypeI64)}}), RecordType([]RecordField{{"owner", OwnedScalarType(TypeI64)}}),
	} {
		if _, ok := DynamicArrayInfo(DynamicArrayType(element)); ok {
			t.Fatal("unsupported concrete nested payload accepted", element)
		}
	}
}
