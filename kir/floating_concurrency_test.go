package kir

import (
	"bytes"
	"strings"
	"testing"
)

func TestFloatingConcurrencyTransportAndProfiles(t *testing.T) {
	for _, typ := range []Type{TypeF32, TypeF64} {
		task, ch := TaskType(typ), ChannelType(typ)
		if !isTask(task) || !isChannel(ch) || !typeUsesFloating(task) || !typeUsesFloating(ch) {
			t.Fatal("floating communication classification", typ)
		}
		bits, text := TypeU64, "9223372036854775808"
		if typ == TypeF32 {
			bits, text = TypeU32, "2147483648"
		}
		worker := Function{Name: "Echo", Symbol: "echo", Parameters: []Value{{Name: "v", Type: typ}}, Result: typ, Body: []Statement{ownedReturn(ownedVar("v", typ))}}
		value := Expression{Op: "bit-cast", Type: typ, Arguments: []Expression{{Op: "constant", Type: bits, Value: text}}}
		start := Expression{Op: "task-start", Type: task, Arguments: []Expression{callableRef("echo", []Type{typ}, typ), value}}
		join := Expression{Op: "task-join", Type: channelSnapshot(typ), Arguments: []Expression{ownedVar("job", task)}}
		m := Module{Version: Version, Name: "floating_tasks", Memory: MemoryHosted, Entry: "result", Functions: []Function{worker, {Name: "Result", Symbol: "result", ExportC: true, Result: typ, Body: []Statement{ownedDeclare("job", start), ownedDeclare("snapshot", join), ownedReturn(Expression{Op: "record-field", Type: typ, Name: "value", Arguments: []Expression{ownedVar("snapshot", join.Type)}})}}}}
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
			t.Fatal("floating task transport", err)
		}
		if _, err := EmitCPP(decoded); err != nil {
			t.Fatal(err)
		}
		for _, handle := range []Type{task, ch} {
			signature := Module{Version: Version, Name: "signature", Memory: MemoryHosted, Entry: "result", Functions: []Function{{Name: "Unused", Symbol: "unused", Parameters: []Value{{Name: "p", Type: handle}}, Result: TypeVoid, Body: []Statement{{Op: "return"}}}, {Name: "Result", Symbol: "result", ExportC: true, Result: TypeI64, Body: []Statement{ownedReturn(Expression{Op: "constant", Type: TypeI64, Value: "0"})}}}}
			cpp, err := EmitCPP(signature)
			if err != nil || !strings.Contains(string(cpp), "floating-point semantics do not permit fast/finite-only math") {
				t.Fatal("signature-only floating communication profile", handle, err)
			}
			if libraryValue(handle) || foreignValueType(handle) || validArrayElementType(handle) {
				t.Fatal("floating handle escaped storage boundary", handle)
			}
		}
		m.Memory = ""
		if Validate(m) == nil {
			t.Fatal("floating task bypassed hosted policy")
		}
	}
	for _, typ := range []Type{TypeC64, TypeC128, TypeString, ParameterType("T"), OwnedScalarType(TypeF64)} {
		if isTask(TaskType(typ)) || isChannel(ChannelType(typ)) {
			t.Fatal("unsupported communication payload", typ)
		}
	}
}
