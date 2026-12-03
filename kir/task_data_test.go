package kir

import (
	"bytes"
	"strings"
	"testing"
)

func TestTaskDataTransportAndProfiles(t *testing.T) {
	inner := RecordType([]RecordField{{"wide", TypeF64}, {"narrow", ArrayType(2, TypeF32)}})
	nested := RecordType([]RecordField{{"points", ArrayType(2, inner)}, {"flag", TypeBool}})
	for _, typ := range []Type{ArrayType(3, TypeI16), inner, nested, ArrayType(0, inner), RecordType(nil)} {
		if !taskData(typ) || !isTask(TaskType(typ)) {
			t.Fatal("copied task data rejected", typ)
		}
		f := Function{Name: "Echo", Symbol: "echo", Parameters: []Value{{Name: "data", Type: typ}}, Result: typ, Body: []Statement{ownedReturn(ownedVar("data", typ))}}
		m := Module{Version: Version, Name: "task_data", Memory: MemoryHosted, Entry: "entry", Functions: []Function{f, {Name: "Unused", Symbol: "unused", Parameters: []Value{{Name: "job", Type: TaskType(typ)}}, Result: TypeVoid, Body: []Statement{{Op: "return"}}}, {Name: "Result", Symbol: "entry", ExportC: true, Result: TypeI64, Body: []Statement{ownedReturn(Expression{Op: "constant", Type: TypeI64, Value: "0"})}}}}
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
			t.Fatal("task data transport", err)
		}
		signature := n
		signature.Functions = n.Functions[1:]
		cpp, err := EmitCPP(signature)
		if err != nil {
			t.Fatal(err)
		}
		if strings.Contains(string(typ), "f64") && !strings.Contains(string(cpp), "floating-point semantics do not permit") {
			t.Fatal("signature-only IEEE profile lost")
		}
		if typ != ArrayType(3, TypeI16) && len(moduleRecordTypes(signature)) == 0 {
			t.Fatal("signature-only task record dependencies lost")
		}
		if validArrayElementType(TaskType(typ)) || libraryValue(TaskType(typ)) || foreignValueType(TaskType(typ)) {
			t.Fatal("task handle escaped storage/ABI boundary")
		}
		if !isChannel(ChannelType(typ)) {
			t.Fatal("copied channel data rejected")
		}
	}
	for _, bad := range []Type{TypeString, TypeC64, TypeC128, OwnedScalarType(TypeI64), ScalarRefType(TypeI64), SharedBoxType(TypeI64), TaskType(TypeI64), ChannelType(TypeI64), ParameterType("T"), DynamicArrayType(TypeI64)} {
		for _, typ := range []Type{bad, ArrayType(0, bad), RecordType([]RecordField{{"value", bad}})} {
			if taskData(typ) || isTask(TaskType(typ)) {
				t.Fatal("non-data payload admitted", typ)
			}
		}
	}
}
