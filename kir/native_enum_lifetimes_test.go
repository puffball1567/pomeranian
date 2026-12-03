package kir

import (
	"bytes"
	"strings"
	"testing"
)

func TestNativeEnumLifetimeProfiles(t *testing.T) {
	for _, base := range []Type{TypeI8, TypeI16, TypeI32, TypeI64, TypeU8, TypeU16, TypeU32, TypeU64} {
		e := NativeEnumType("enums.hpp", "api::Mode", base)
		for _, typ := range []Type{SharedBoxType(e), WeakBoxType(e), BoundedBoxType(e)} {
			m := enumOwnerModule(base)
			slots := uint32(2)
			m.BoxSlots = &slots
			m.Functions = []Function{
				{Name: "Read", Symbol: "read", Parameters: []Value{{Name: "p", Type: typ}}, Result: typ, Body: []Statement{ownedReturn(ownedVar("p", typ))}},
				m.Functions[len(m.Functions)-1],
			}
			data, _, err := Encode(m)
			if err != nil {
				t.Fatal(typ, err)
			}
			n, err := Decode(data)
			if err != nil {
				t.Fatal(err)
			}
			again, _, err := Encode(n)
			if err != nil || !bytes.Equal(data, again) {
				t.Fatal("enum handle transport", err)
			}
			cpp, err := EmitCPP(n)
			if err != nil || !strings.Contains(string(cpp), `#include "enums.hpp"`) || !strings.Contains(string(cpp), "std::underlying_type_t<api::Mode>") {
				t.Fatal("wrapped enum metadata", typ, err)
			}
			mode := OwnershipBorrow
			if isBoundedBox(typ) {
				mode = OwnershipConsume
			}
			if InferOwnership(n).Functions[0].Parameters[0].Ownership != mode {
				t.Fatal("handle mode", typ)
			}
			if validArrayElementType(typ) || functionValueSlot(typ) || libraryValue(typ) || foreignValueType(typ) {
				t.Fatal("handle escaped storage/ABI restrictions", typ)
			}
			if isMoveOnly(typ) != isBoundedBox(typ) {
				t.Fatal("handle copy policy", typ)
			}
			if !borrowedControlValueType(Function{}, typ) || genericCopyValueType(Function{}, typ) {
				t.Fatal("control admission changed generic copy policy", typ)
			}
			if isBoundedBox(typ) {
				bad := n
				bad.BoxSlots = nil
				if Validate(bad) == nil {
					t.Fatal("bounded enum admitted without configured capacity")
				}
			}
			bad := n
			bad.Memory = ""
			if Validate(bad) == nil {
				t.Fatal("native header admitted without hosted profile")
			}
			if _, err := EmitGo(n, "generated"); err == nil {
				t.Fatal("enum handle admitted to retained Go")
			}
		}
		other := NativeEnumType("enums.hpp", "api::Other", base)
		for _, expression := range []Expression{
			{Op: "shared-new", Type: SharedBoxType(e), Arguments: []Expression{ownedVar("v", other)}},
			{Op: "weak-new", Type: WeakBoxType(other), Arguments: []Expression{ownedVar("p", SharedBoxType(e))}},
			{Op: "shared-read", Type: RecordType([]RecordField{{"ok", TypeBool}, {"value", other}}), Arguments: []Expression{ownedVar("p", SharedBoxType(e))}},
		} {
			if validateSharedBox(expression) == nil {
				t.Fatal("shared enum identity erased", expression.Op)
			}
		}
		for _, expression := range []Expression{
			{Op: "bounded-new", Type: BoundedBoxType(e), Arguments: []Expression{ownedVar("v", other)}},
			{Op: "bounded-write", Type: TypeBool, Arguments: []Expression{ownedVar("p", BoundedBoxType(e)), ownedVar("v", other)}},
			{Op: "bounded-read", Type: RecordType([]RecordField{{"ok", TypeBool}, {"value", other}}), Arguments: []Expression{ownedVar("p", BoundedBoxType(e))}},
		} {
			if validateBoundedBoxExpression(expression) == nil {
				t.Fatal("bounded enum identity erased", expression.Op)
			}
		}
		for _, payload := range []Type{OwnedScalarType(e), SharedBoxType(e), WeakBoxType(e), BoundedBoxType(e), DynamicArrayType(e), TypeString} {
			if isSharedBox(SharedBoxType(payload)) || isWeakBox(WeakBoxType(payload)) || isBoundedBox(BoundedBoxType(payload)) {
				t.Fatal("nested or unmodeled storage admitted", payload)
			}
		}
	}
}
