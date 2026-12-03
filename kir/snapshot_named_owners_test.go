package kir

import (
	"bytes"
	"strings"
	"testing"
)

func namedSnapshotFlow(receiver, owner Type) ownershipFlow {
	return ownershipFlow{types: map[string]Type{"self": receiver, "input": owner}, modes: map[string]OwnershipMode{}, moved: map[string]bool{}, readOnly: map[string]bool{}, references: map[string]referenceOrigins{}}
}

func TestNamedSnapshotModes(t *testing.T) {
	receiver := RecordType([]RecordField{{"owner", OwnedScalarType(TypeI64)}})
	for _, owner := range []Type{OwnedScalarType(TypeI64), DynamicArrayType(OwnedScalarType(TypeI64)), receiver, BoundedBoxType(TypeI64), NativeObjectType("native.hpp", "Native")} {
		for _, mode := range []OwnershipMode{OwnershipBorrow, OwnershipBorrowMut, OwnershipConsume} {
			for _, fresh := range []bool{false, true} {
				f := Function{Symbol: "use", Parameters: []Value{{Name: "self", Type: receiver, NoConsume: true, Ownership: OwnershipBorrowMut}, {Name: "input", Type: owner, Ownership: mode}}, Result: TypeI64}
				fs := map[string]Function{"use": f, "make": {Symbol: "make", Result: receiver}}
				e := ownedCall("use", TypeI64, ownedVar("self", receiver), ownedVar("input", owner))
				e.SnapshotArguments = true
				if fresh {
					e.Arguments[0] = ownedCall("make", receiver)
				}
				if !snapshotOwnerCall(e, fs) {
					t.Fatal("whole named owner rejected", owner, mode, fresh)
				}
				flow := namedSnapshotFlow(receiver, owner)
				if err := validateOwnershipValue(e, &flow, fs); err != nil || flow.moved["input"] != (mode == OwnershipConsume) || flow.moved["self"] {
					t.Fatal("named passing mode changed", owner, mode, fresh, err, flow.moved)
				}
				cpp, err := emitCPPExpressionWithEffects(e, map[string]string{"self": "receiver", "input": "source"}, fs, map[string]bool{})
				if err != nil || !strings.Contains(cpp, "auto& kir_snapshot1 = source;") {
					t.Fatal("named owner must retain its storage", err, cpp)
				}
				if strings.Contains(cpp, "std::move(kir_snapshot1)") != (mode == OwnershipConsume) {
					t.Fatal("owner must move only into consuming call", cpp)
				}
			}
		}
	}
}

func TestNamedSnapshotAliasesAndOrder(t *testing.T) {
	receiver := RecordType([]RecordField{{"owner", OwnedScalarType(TypeI64)}})
	owner := OwnedScalarType(TypeI64)
	for _, mode := range []OwnershipMode{OwnershipBorrow, OwnershipBorrowMut, OwnershipConsume} {
		f := Function{Symbol: "use", Parameters: []Value{{Name: "self", Type: receiver, NoConsume: true, Ownership: OwnershipBorrowMut}, {Name: "input", Type: owner, Ownership: mode}, {Name: "value", Type: TypeI64, Ownership: OwnershipValue}}, Result: TypeI64}
		fs := map[string]Function{"use": f, "step": {Symbol: "step", Parameters: []Value{{Name: "input", Type: owner, Ownership: OwnershipBorrowMut}}, Result: TypeI64}}
		e := ownedCall("use", TypeI64, ownedVar("self", receiver), ownedVar("input", owner), ownedCall("step", TypeI64, ownedVar("input", owner)))
		e.SnapshotArguments = true
		flow := namedSnapshotFlow(receiver, owner)
		if err := validateOwnershipValue(e, &flow, fs); err != nil {
			t.Fatal("completed mutation must precede final passing", mode, err)
		}
		flow = namedSnapshotFlow(receiver, owner)
		fs["outer"] = Function{Symbol: "outer", Parameters: []Value{{Type: owner, Ownership: OwnershipBorrow}, {Type: TypeI64, Ownership: OwnershipValue}}, Result: TypeI64}
		outer := ownedCall("outer", TypeI64, ownedVar("input", owner), e)
		if err := validateOwnershipValue(outer, &flow, fs); err == nil || !strings.Contains(err.Error(), "incompatible") {
			t.Fatal("completed argument mutation must remain visible outside the call", mode, err)
		}
		// Consuming the source while computing a value invalidates the
		// retained name before the final invocation can use it.
		step := fs["step"]
		step.Parameters[0].Ownership = OwnershipConsume
		fs["step"] = step
		flow = namedSnapshotFlow(receiver, owner)
		if err := validateOwnershipValue(e, &flow, fs); err == nil || !strings.Contains(err.Error(), "used after consume") {
			t.Fatal("retained source must be rechecked", mode, err)
		}
	}
	for _, mode := range []OwnershipMode{OwnershipBorrow, OwnershipBorrowMut, OwnershipConsume} {
		f := Function{Symbol: "pair", Parameters: []Value{{Name: "self", Type: receiver, NoConsume: true, Ownership: OwnershipBorrow}, {Name: "a", Type: owner, Ownership: mode}, {Name: "b", Type: owner, Ownership: OwnershipBorrow}}, Result: TypeI64}
		e := ownedCall("pair", TypeI64, ownedVar("self", receiver), ownedVar("input", owner), ownedVar("input", owner))
		e.SnapshotArguments = true
		flow := namedSnapshotFlow(receiver, owner)
		err := validateOwnershipValue(e, &flow, map[string]Function{"pair": f})
		if mode == OwnershipBorrow && err != nil || mode != OwnershipBorrow && (err == nil || !strings.Contains(err.Error(), "incompatible")) {
			t.Fatal("final aliases must share one invocation", mode, err)
		}
	}
}

func TestNamedSnapshotTransportAndBoundaries(t *testing.T) {
	m := freshSnapshotModule()
	owner := OwnedScalarType(TypeU32)
	decl := ownedDeclare("incoming", ownedNew(effectConstant(42)))
	call := m.Functions[2].Body[1]
	call.Value.Arguments[1] = ownedVar("incoming", owner)
	m.Functions[2].Body = append(m.Functions[2].Body[:1], decl, call, m.Functions[2].Body[2])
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
		t.Fatal("unstable named owner transport", err)
	}
	if _, err := EmitCPP(n); err != nil {
		t.Fatal(err)
	}
	for _, typ := range []Type{TypeString, SharedBoxType(TypeU32), ScalarRefType(TypeU32), TaskType(TypeU32), ChannelType(TypeU32)} {
		if namedSnapshotOwner(ownedVar("input", typ), OwnershipBorrow) {
			t.Fatal("non-owning lifetime must retain its own profile", typ)
		}
	}
	field := Expression{Op: "record-field", Name: "owner", Type: owner}
	if namedSnapshotOwner(field, OwnershipBorrow) {
		t.Fatal("projected fields are not whole named bindings")
	}
}

func TestNamedSnapshotKeepsCapabilities(t *testing.T) {
	receiver := RecordType([]RecordField{{"owner", OwnedScalarType(TypeI64)}})
	owner := OwnedScalarType(TypeI64)
	f := Function{Symbol: "use", Parameters: []Value{{Name: "self", Type: receiver, NoConsume: true, Ownership: OwnershipBorrow}, {Name: "input", Type: owner, Ownership: OwnershipBorrowMut}}, Result: TypeI64}
	e := ownedCall("use", TypeI64, ownedVar("self", receiver), ownedVar("input", owner))
	e.SnapshotArguments = true
	for _, tc := range []struct {
		name, want string
		change     func(*ownershipFlow)
	}{
		{"readonly name", "read-only local", func(flow *ownershipFlow) { flow.readOnly["input"] = true }},
		{"readonly parameter", "read-only borrow", func(flow *ownershipFlow) { flow.modes["input"] = OwnershipBorrow }},
		{"live view", "live read-only reference", func(flow *ownershipFlow) { flow.references["view"] = referenceOrigins{"input"} }},
	} {
		t.Run(tc.name, func(t *testing.T) {
			flow := namedSnapshotFlow(receiver, owner)
			tc.change(&flow)
			if err := validateOwnershipValue(e, &flow, map[string]Function{"use": f}); err == nil || !strings.Contains(err.Error(), tc.want) {
				t.Fatal("named staging weakened a capability", err)
			}
		})
	}
	flow := namedSnapshotFlow(receiver, owner)
	outer := ownedCall("outer", TypeI64, ownedVar("input", owner), e)
	if err := validateOwnershipValue(outer, &flow, map[string]Function{"use": f, "outer": {Symbol: "outer", Parameters: []Value{{Type: owner, Ownership: OwnershipBorrow}, {Type: TypeI64, Ownership: OwnershipValue}}, Result: TypeI64}}); err == nil || !strings.Contains(err.Error(), "incompatible") {
		t.Fatal("enclosing expression lost exclusive argument use", err)
	}
	f.Parameters[1].Ownership = OwnershipConsume
	flow = namedSnapshotFlow(receiver, owner)
	flow.modes["input"] = OwnershipBorrowMut
	if err := validateOwnershipValue(e, &flow, map[string]Function{"use": f}); err == nil || !strings.Contains(err.Error(), "cannot be passed to consuming") {
		t.Fatal("borrowed source cannot become a transferred owner", err)
	}
}
