package kir

import (
	"strings"
	"testing"
)

func TestNativeOwnerFactoryShapes(t *testing.T) {
	native := NativeObjectType("native.hpp", "Native")
	box := OwnedScalarType(TypeI64)
	record := RecordType([]RecordField{{"owner", box}, {"tag", TypeI64}})
	p := ownedVar("p", native)
	for _, result := range []Type{box, record, BoundedBoxType(TypeI64)} {
		call := ownedCall("factory", result, p)
		for _, e := range []Expression{call, selectValue(effectBool(true), call, call)} {
			if !ownerSelectionBranch(e) {
				t.Fatal("stable native factory rejected", result, e.Op)
			}
			if isBoundedBox(result) && !stableBoundedSnapshotOwner(e) {
				t.Fatal("native factory snapshot rejected", e.Op)
			}
		}
		for _, arg := range []Expression{{Op: "record-field", Name: "owner", Type: native, Arguments: []Expression{p}}} {
			if ownerSelectionBranch(ownedCall("factory", result, arg)) {
				t.Fatal("native field admitted", arg.Op)
			}
		}
	}
	if !ownerSelectionBranch(p) {
		t.Fatal("whole native selection rejected")
	}
	call := ownedCall("factory", BoundedBoxType(TypeI64), p)
	call.TypeArguments = []Type{TypeString}
	if !stableBoundedSnapshotOwner(call) {
		t.Fatal("closed generic native factory rejected")
	}
	call.TypeArguments = []Type{ParameterType("T")}
	if stableBoundedSnapshotOwner(call) {
		t.Fatal("symbolic generic native factory admitted")
	}
}

func TestNativeOwnerFactoryAliases(t *testing.T) {
	native := NativeObjectType("native.hpp", "Native")
	token := BoundedBoxType(TypeI64)
	checked := RecordType([]RecordField{{"ok", TypeBool}, {"value", TypeI64}})
	for _, mode := range []OwnershipMode{OwnershipBorrow, OwnershipBorrowMut, OwnershipConsume} {
		p := ownedVar("p", native)
		read := Expression{Op: "bounded-read", Type: checked, Arguments: []Expression{ownedCall("factory", token, p)}}
		fs := map[string]Function{"factory": {Symbol: "factory", Parameters: []Value{{Name: "p", Type: native, Ownership: mode}}, Result: token}, "observe": {Symbol: "observe", Parameters: []Value{{Name: "p", Type: native, Ownership: OwnershipBorrow}, {Name: "v", Type: checked}}, Result: TypeI64}}
		flow := ownershipFlow{types: map[string]Type{"p": native}, modes: map[string]OwnershipMode{}, moved: map[string]bool{}, readOnly: map[string]bool{}, references: map[string]referenceOrigins{}}
		e := ownedCall("observe", TypeI64, p, read)
		if !cppStableOwnerCallArguments(e, fs) {
			t.Fatal("stable native snapshot shape rejected", mode)
		}
		err := validateOwnershipValue(e, &flow, fs)
		if mode == OwnershipBorrow {
			if err != nil {
				t.Fatal(err)
			}
		} else if err == nil || !strings.Contains(err.Error(), "incompatible within one expression") {
			t.Fatal("native alias mode bypass", mode, err)
		}
	}
}

func TestNativeOwnerFactoryLazyValues(t *testing.T) {
	native := NativeObjectType("native.hpp", "Native")
	p := ownedVar("p", native)
	for _, mode := range []OwnershipMode{OwnershipBorrow, OwnershipBorrowMut, OwnershipConsume} {
		fs := map[string]Function{"use": {Symbol: "use", Parameters: []Value{{Name: "p", Type: native, Ownership: mode}}, Result: TypeI64}}
		call := ownedCall("use", TypeI64, p)
		if !conditionalBoxArgument(call) {
			t.Fatal("native scalar call rejected", mode)
		}
		for _, e := range []Expression{selectValue(effectBool(true), call, effectConstant(0)), effectBinary("&&", TypeBool, effectBool(false), effectBinary("==", TypeBool, call, effectConstant(0)))} {
			flow := ownershipFlow{types: map[string]Type{"p": native}, modes: map[string]OwnershipMode{}, moved: map[string]bool{}, readOnly: map[string]bool{}, references: map[string]referenceOrigins{}}
			if err := validateOwnershipValue(e, &flow, fs); err != nil {
				t.Fatal("lazy native flow", mode, err)
			}
			if flow.moved["p"] != (mode == OwnershipConsume) {
				t.Fatal("lazy native consume join lost", mode)
			}
			flow.readOnly["p"] = true
			flow.moved["p"] = false
			err := validateOwnershipValue(e, &flow, fs)
			if (err != nil) != (mode == OwnershipBorrowMut) {
				t.Fatal("lazy native const check", mode, err)
			}
		}
	}
	if conditionalBoxArgument(p) {
		t.Fatal("bare native owner became copyable")
	}
}

func TestNativeOwnerFactoryLazyConflicts(t *testing.T) {
	native := NativeObjectType("native.hpp", "Native")
	p := ownedVar("p", native)
	fs := map[string]Function{}
	for name, mode := range map[string]OwnershipMode{"read": OwnershipBorrow, "change": OwnershipBorrowMut, "take": OwnershipConsume} {
		fs[name] = Function{Symbol: name, Parameters: []Value{{Name: "p", Type: native, Ownership: mode}}, Result: TypeI64}
	}
	fs["observe"] = Function{Symbol: "observe", Parameters: []Value{{Name: "p", Type: native, Ownership: OwnershipBorrow}, {Name: "v", Type: TypeI64}}, Result: TypeI64}
	read := ownedCall("read", TypeI64, p)
	take := ownedCall("take", TypeI64, p)
	for _, e := range []Expression{
		ownedCall("observe", TypeI64, p, selectValue(effectBool(true), ownedCall("change", TypeI64, p), effectConstant(0))),
		ownedCall("observe", TypeI64, p, selectValue(effectBool(false), take, effectConstant(0))),
		selectValue(effectBinary(">", TypeBool, take, effectConstant(0)), read, effectConstant(0)),
	} {
		flow := ownershipFlow{types: map[string]Type{"p": native}, modes: map[string]OwnershipMode{}, moved: map[string]bool{}, readOnly: map[string]bool{}, references: map[string]referenceOrigins{}}
		if err := validateOwnershipValue(e, &flow, fs); err == nil {
			t.Fatal("lazy native conflict admitted", e.Op)
		}
	}
}
