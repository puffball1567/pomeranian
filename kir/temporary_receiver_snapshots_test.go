package kir

import (
	"bytes"
	"reflect"
	"strings"
	"testing"
)

func temporaryReceiverModule() Module {
	m := snapshotCallModule()
	m.Functions[2].Body[1].Value.Arguments[0] = *m.Functions[2].Body[0].Value
	return m
}

func TestTemporaryReceiverSnapshots(t *testing.T) {
	for _, kind := range []string{"construction", "factory", "selection", "no arguments"} {
		t.Run(kind, func(t *testing.T) {
			m := temporaryReceiverModule()
			call := m.Functions[2].Body[1].Value
			typ := call.Arguments[0].Type
			switch kind {
			case "factory":
				call.Arguments[0] = ownedCall("pass", typ, call.Arguments[0])
			case "selection":
				call.Arguments[0] = selectValue(effectBool(true), call.Arguments[0], call.Arguments[0])
			case "no arguments":
				call.Target, call.Type = "read", TypeU32
				call.Arguments = call.Arguments[:1]
			}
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
				t.Fatal("unstable temporary receiver transport", err)
			}
			cpp, err := EmitCPP(n)
			if err != nil || !strings.Contains(string(cpp), "auto kir_receiver = ") {
				t.Fatal("receiver must have retained owning storage", err)
			}
			if got := snapshotOwnerCallOrder(*call); len(got) != len(call.Arguments) || got[0] != 0 {
				t.Fatal("temporary receiver must execute first", got)
			}
		})
	}
	call := snapshotCallModule().Functions[2].Body[1].Value
	if got := snapshotOwnerCallOrder(*call); !reflect.DeepEqual(got, []int{1, 0}) {
		t.Fatal("named receiver must retain its late borrow", got)
	}
}

func TestTemporaryReceiverTransfersPrecedeArguments(t *testing.T) {
	m := temporaryReceiverModule()
	call := m.Functions[2].Body[1].Value
	typ := call.Arguments[0].Type
	// pass consumes r while constructing the independent receiver. The later
	// explicit argument must not read the moved source binding.
	call.Arguments[0] = ownedCall("pass", typ, ownedVar("r", typ))
	if err := Validate(m); err == nil || !strings.Contains(err.Error(), "used after consume") {
		t.Fatal("receiver transfers must precede argument observations", err)
	}
	call.Arguments[1] = effectConstant(42)
	// The old return also reads r: retaining a temporary must not resurrect it.
	if err := Validate(m); err == nil || !strings.Contains(err.Error(), "used after consume") {
		t.Fatal("receiver transfer must remain visible after the call", err)
	}
	m.Functions[2].Body[len(m.Functions[2].Body)-1] = ownedReturn(effectConstant(42))
	if err := Validate(m); err != nil {
		t.Fatal("independent receiver should be borrowable after source transfer", err)
	}
}

func TestTemporaryReceiverKeepsEnclosingConflicts(t *testing.T) {
	m := InferOwnership(temporaryReceiverModule())
	call := *m.Functions[2].Body[1].Value
	typ := call.Arguments[0].Type
	call.Arguments[0] = ownedCall("pass", typ, ownedVar("r", typ))
	call.Arguments[1], call.Type = effectConstant(1), TypeU32
	functions := functionMap(m)
	f := functions[call.Target]
	f.Result = TypeU32
	functions[call.Target] = f
	flow := ownershipFlow{types: map[string]Type{"r": typ}, modes: map[string]OwnershipMode{}, moved: map[string]bool{}, readOnly: map[string]bool{}, references: map[string]referenceOrigins{}}
	e := effectBinary("+", TypeU32, call, ownedCall("read", TypeU32, ownedVar("r", typ)))
	if err := validateOwnershipValue(e, &flow, functions); err == nil || !strings.Contains(err.Error(), "used after consume") {
		t.Fatal("enclosing alias must retain the receiver transfer", err)
	}
}
