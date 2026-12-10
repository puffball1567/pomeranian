package kir

import (
	"strings"
	"testing"
)

func TestAtomicSharedStorageContract(t *testing.T) {
	typ := SharedAtomicType(TypeI64)
	value := Expression{Op: "constant", Type: TypeI64, Value: "24"}
	newHandle := Expression{Op: "atomic-new", Type: typ, Arguments: []Expression{value}}
	handle := Expression{Op: "variable", Type: typ, Name: "counter"}
	load := Expression{Op: "atomic-load", Type: sharedAtomicResult("atomic-load", TypeI64), Operator: "acquire", Arguments: []Expression{handle}}
	valueField := Expression{Op: "record-field", Type: TypeI64, Name: "value", Arguments: []Expression{load}}
	old := Expression{Op: "constant", Type: TypeI64, Value: "0"}
	wait := Expression{Op: "atomic-wait", Type: TypeBool, Operator: "acquire", Arguments: []Expression{handle, old}}
	notify := Expression{Op: "atomic-notify-all", Type: TypeBool, Arguments: []Expression{handle}}
	m := Module{Version: Version, Memory: MemoryHosted, Name: "sharedAtomic", Entry: "result", Functions: []Function{{
		Name: "result", Symbol: "result", Result: TypeI64, ExportC: true,
		Body: []Statement{
			{Op: "declare", Name: "counter", Type: typ, ReadOnly: true, Value: &newHandle},
			{Op: "discard", Value: &wait},
			{Op: "discard", Value: &notify},
			{Op: "return", Value: &valueField},
		},
	}}}
	encoded, _, err := Encode(m)
	if err != nil {
		t.Fatal(err)
	}
	m, err = Decode(encoded)
	if err != nil {
		t.Fatal(err)
	}
	if !m.RequiresNativeThreads() {
		t.Fatal("shared atomics did not declare the native thread runtime")
	}
	cpp, err := EmitCPP(m)
	if err != nil {
		t.Fatal(err)
	}
	for _, fragment := range []string{"std::make_shared<std::atomic<T>>", "if (!", "->wait(", "->notify_all()", "->load(std::memory_order_acquire)"} {
		if !strings.Contains(string(cpp), fragment) {
			t.Errorf("generated C++ is missing %q", fragment)
		}
	}
	if _, err := EmitGo(m, "sample"); err == nil || !strings.Contains(err.Error(), "Atomic handles require C++ output") {
		t.Fatalf("Go emitter got %v", err)
	}
	m.Memory = ""
	if err := Validate(m); err == nil || !strings.Contains(err.Error(), "Atomic handles require hosted memory") {
		t.Fatalf("non-hosted validation got %v", err)
	}
	load.Type = TypeI64
	wait.Operator = "release"
	notify.Operator = "seq_cst"
	for _, invalid := range []Expression{load, wait, notify,
		{Op: "atomic-nil", Type: SharedAtomicType(TypeF32)},
		{Op: "atomic-store", Type: TypeVoid, Operator: "release", Arguments: []Expression{handle, value}},
		{Op: "atomic-notify-one", Type: TypeBool, Arguments: []Expression{value}},
	} {
		if validateAtomicOperation(invalid) == nil {
			t.Errorf("accepted invalid Atomic expression: %+v", invalid)
		}
	}
}
