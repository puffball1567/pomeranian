package kir

import (
	"bytes"
	"strings"
	"testing"
)

func TestChannelDataTransportAndProfiles(t *testing.T) {
	inner := RecordType([]RecordField{{"v", TypeF64}})
	for _, typ := range []Type{ArrayType(2, TypeI16), RecordType(nil), ArrayType(0, inner), RecordType([]RecordField{{"rows", ArrayType(2, inner)}, {"flag", TypeBool}})} {
		ch := ChannelType(typ)
		v := ownedVar("c", ch)
		for _, e := range []Expression{{Op: "channel-nil", Type: ch}, {Op: "channel-new", Type: ch, Arguments: []Expression{{Op: "constant", Type: TypeI64, Value: "2"}}}, {Op: "channel-send", Type: TypeBool, Arguments: []Expression{v, ownedVar("data", typ)}}, {Op: "channel-receive", Type: channelSnapshot(typ), Arguments: []Expression{v}}} {
			if err := validateChannelExpression(e); err != nil {
				t.Fatal(err)
			}
		}
		m := Module{Version: Version, Name: "channel_data", Memory: MemoryHosted, Entry: "entry", Functions: []Function{
			{Name: "Unused", Symbol: "unused", Parameters: []Value{{Name: "c", Type: ch}}, Result: TypeVoid, Body: []Statement{{Op: "return"}}},
			{Name: "Result", Symbol: "entry", ExportC: true, Result: TypeI64, Body: []Statement{ownedReturn(Expression{Op: "constant", Type: TypeI64, Value: "0"})}},
		}}
		data, _, err := Encode(m)
		if err != nil {
			t.Fatal(err)
		}
		n, err := Decode(data)
		if err != nil {
			t.Fatal(err)
		}
		again, _, err := Encode(n)
		if err != nil || !bytes.Equal(data, again) {
			t.Fatal("channel data transport", err)
		}
		cpp, err := EmitCPP(n)
		if err != nil {
			t.Fatal(err)
		}
		if strings.Contains(string(typ), "f64") && !strings.Contains(string(cpp), "floating-point semantics do not permit") {
			t.Fatal("signature-only IEEE profile lost")
		}
		if typ != ArrayType(2, TypeI16) && len(moduleRecordTypes(m)) == 0 {
			t.Fatal("signature-only channel record dependencies lost")
		}
		if !isRecord(typ) && !moduleUsesArrays(m) {
			t.Fatal("signature-only array dependency lost")
		}
		if isArray(ArrayType(1, ch)) || isRecord(RecordType([]RecordField{{"c", ch}})) || libraryValue(ch) || foreignValueType(ch) {
			t.Fatal("channel escaped storage/public boundaries")
		}
	}
	for _, bad := range []Type{TypeString, TypeC64, TypeC128, OwnedScalarType(TypeI64), ScalarRefType(TypeI64), SharedBoxType(TypeI64), TaskType(TypeI64), ChannelType(TypeI64), ParameterType("T"), DynamicArrayType(TypeI64)} {
		for _, typ := range []Type{bad, ArrayType(0, bad), RecordType([]RecordField{{"value", bad}})} {
			if isChannel(ChannelType(typ)) {
				t.Fatal("non-data channel admitted", typ)
			}
		}
	}
	ch := ownedVar("c", ChannelType(ArrayType(2, TypeI64)))
	for _, e := range []Expression{
		{Op: "channel-send", Type: TypeBool, Arguments: []Expression{ch, ownedVar("data", ArrayType(3, TypeI64))}},
		{Op: "channel-receive", Type: channelSnapshot(ArrayType(2, TypeU64)), Arguments: []Expression{ch}},
	} {
		if err := validateChannelExpression(e); err == nil {
			t.Fatal("mismatched channel data accepted")
		}
	}
}
