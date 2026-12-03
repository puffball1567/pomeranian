package kir

import (
	"strings"
	"testing"
)

func channelTestModule() Module {
	ch := ChannelType(TypeI64)
	variable := Expression{Op: "variable", Name: "channel", Type: ch}
	present := Expression{Op: "channel-has", Type: TypeBool, Arguments: []Expression{variable}}
	worker := Function{Name: "Worker", Symbol: "worker", Parameters: []Value{{Name: "channel", Type: ch}}, Result: TypeBool, Body: []Statement{ownedReturn(present)}}
	create := Expression{Op: "channel-new", Type: ch, Arguments: []Expression{{Op: "constant", Type: TypeI64, Value: "2"}}}
	start := Expression{Op: "task-start", Type: TaskType(TypeBool), Arguments: []Expression{callableRef("worker", []Type{ch}, TypeBool), variable}}
	join := Expression{Op: "task-join", Type: channelSnapshot(TypeBool), Arguments: []Expression{ownedVar("job", start.Type)}}
	return Module{Version: Version, Name: "channels", Memory: MemoryHosted, Entry: "result", Functions: []Function{worker,
		{Name: "Result", Symbol: "result", Result: TypeBool, ExportC: true, Body: []Statement{ownedDeclare("channel", create), ownedDeclare("job", start), ownedDeclare("snapshot", join), ownedReturn(Expression{Op: "record-field", Type: TypeBool, Name: "value", Arguments: []Expression{ownedVar("snapshot", join.Type)}})}}}}
}

func TestChannelsValidationAndEmission(t *testing.T) {
	m := channelTestModule()
	if err := Validate(m); err != nil {
		t.Fatal(err)
	}
	if InferOwnership(m).Functions[0].Parameters[0].Ownership != OwnershipValue || isOwnershipBearing(ChannelType(TypeI64)) {
		t.Fatal("synchronized channels must pass as independent copied capabilities, not exclusive owner borrows")
	}
	data, _, err := Encode(m)
	if err != nil {
		t.Fatal(err)
	}
	if _, err = Decode(data); err != nil {
		t.Fatal(err)
	}
	cpp, err := EmitCPP(m)
	if err != nil {
		t.Fatal(err)
	}
	for _, token := range []string{"condition_variable", "channel->closed", "channel->readable.notify_all()", "kir_start_task<bool, std::shared_ptr<kir_channel_state<std::int64_t>>>"} {
		if !strings.Contains(string(cpp), token) {
			t.Fatal("missing native channel operation", token)
		}
	}
	if _, err = EmitGo(m, "main"); err == nil {
		t.Fatal("channel escaped into retired Go backend")
	}
	for _, typ := range []Type{TypeBool, TypeI8, TypeU8, TypeI16, TypeU16, TypeI32, TypeU32, TypeI64, TypeU64} {
		ch := ChannelType(typ)
		v := ownedVar("c", ch)
		for _, e := range []Expression{{Op: "channel-nil", Type: ch}, {Op: "channel-new", Type: ch, Arguments: []Expression{{Op: "constant", Type: TypeI64, Value: "3"}}}, {Op: "channel-send", Type: TypeBool, Arguments: []Expression{v, ownedVar("value", typ)}}, {Op: "channel-receive", Type: channelSnapshot(typ), Arguments: []Expression{v}}, {Op: "channel-close", Type: TypeBool, Arguments: []Expression{v}}} {
			if err := validateChannelExpression(e); err != nil {
				t.Fatal(err)
			}
		}
		if isArray(ArrayType(1, ch)) || isRecord(RecordType([]RecordField{{"c", ch}})) || libraryValue(ch) {
			t.Fatal("channel escaped storage/public profile")
		}
	}
}

func TestChannelsRejections(t *testing.T) {
	for _, mutate := range []func(*Module){
		func(m *Module) { m.Memory = "" },
		func(m *Module) { m.Functions[0].ExportC = true },
		func(m *Module) { m.Functions[0].Parameters[0].Ownership = OwnershipBorrow },
		func(m *Module) { m.Functions[1].Body[0].Type = ChannelType(TypeString) },
		func(m *Module) { m.Functions[1].Body[0].Value.Arguments[0].Type = TypeBool },
	} {
		m := channelTestModule()
		mutate(&m)
		if err := Validate(m); err == nil {
			t.Fatal("invalid channel module accepted")
		}
	}
	v := ownedVar("c", ChannelType(TypeI64))
	for _, e := range []Expression{
		{Op: "channel-new", Type: v.Type},
		{Op: "channel-new", Type: v.Type, Arguments: []Expression{{Op: "constant", Type: TypeU64, Value: "1"}}},
		{Op: "channel-send", Type: TypeBool, Arguments: []Expression{v, ownedVar("x", TypeBool)}},
		{Op: "channel-receive", Type: channelSnapshot(TypeBool), Arguments: []Expression{v}},
		{Op: "channel-close", Type: TypeBool, Arguments: []Expression{v}, Target: "unrelated"},
	} {
		if err := validateChannelExpression(e); err == nil {
			t.Fatal("invalid channel operation accepted")
		}
	}
}
