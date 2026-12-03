package kir

import (
	"bytes"
	"encoding/hex"
	"strings"
	"testing"
)

func TestTemporaryFieldTransferTransport(t *testing.T) {
	for _, element := range []Type{TypeBool, TypeI8, TypeI16, TypeI32, TypeI64, TypeU8, TypeU16, TypeU32, TypeU64} {
		box := OwnedScalarType(element)
		record := RecordType([]RecordField{{"owner", box}, {"extra", box}, {"tag", TypeI64}})
		n := ownedVar("n", element)
		value := Expression{Op: "record-new", Type: record, Fields: []string{"owner", "extra", "tag"}, Arguments: []Expression{ownedNew(n), ownedNew(n), {Op: "constant", Type: TypeI64, Value: "7"}}}
		one := Expression{Op: "constant", Type: element, Value: "1"}
		if element == TypeBool {
			one.Value = "true"
		}
		field := projectedField(ownedCall("fresh", record, n), "owner", box)
		m := Module{Version: Version, Memory: MemoryHosted, Name: "field_transfer", Entry: "entry", Functions: []Function{
			{Name: "Fresh", Symbol: "fresh", Parameters: []Value{{Name: "n", Type: element}}, Result: record, Body: []Statement{ownedReturn(value)}},
			{Name: "Pick", Symbol: "pick", Parameters: []Value{{Name: "n", Type: element}}, Result: box, Body: []Statement{ownedReturn(field)}},
			{Name: "entry", Symbol: "entry", ExportC: true, Result: element, Body: []Statement{ownedDeclare("p", ownedCall("pick", box, one)), ownedReturn(ownedRead(ownedVar("p", box)))}},
		}}
		if !ownerSelectionBranch(field) || !wholeOwnerCallArgument(field) {
			t.Fatal("temporary field cannot supply an owner", element)
		}
		if ownerCallRValue(field) {
			t.Fatal("field borrow would stage a detached Box instead of its whole record")
		}
		data, _, err := Encode(m)
		if err != nil {
			t.Fatal(element, err)
		}
		m, err = Decode(data)
		if err != nil {
			t.Fatal(err)
		}
		again, _, err := Encode(m)
		if err != nil || !bytes.Equal(data, again) {
			t.Fatal("field transfer transport", err)
		}
		if _, err := EmitCPP(m); err != nil {
			t.Fatal("field transfer emission", element, err)
		}
		if _, err := EmitGo(m, "generated"); err == nil {
			t.Fatal("C++ owner transfer reached retained Go emitter")
		}
	}
}

func TestTemporaryFieldTransferTargetIsolation(t *testing.T) {
	for _, op := range []string{"record-set", "value-set"} {
		m := fieldReplacementModule(TypeI64, op, "fresh")
		store := &m.Functions[1]
		r := ownedVar("r", store.Parameters[0].Type)
		fresh := *m.Functions[2].Body[0].Value
		incoming := projectedField(selectValue(ownedVar("flag", TypeBool), r, fresh), "owner", store.Body[0].Value.Type)
		store.Body[0].Value = &incoming
		if err := Validate(m); err == nil || !strings.Contains(err.Error(), "cannot mutate or consume") {
			t.Fatal("field extraction consumed its replacement target", op, err)
		}
	}
}

// Generic resource modes must not detach an untracked copy-value field.
func TestTemporaryFieldTransferGenericCopies(t *testing.T) {
	p := ParameterType("T")
	record := RecordType([]RecordField{{"value", p}})
	generic := []TypeParameter{{Name: "T", Constraint: "comparable"}}
	take := Function{Name: "Take", Symbol: "generic_take", TypeParameters: generic, Parameters: []Value{{Name: "value", Type: p, Ownership: OwnershipConsume}}, Result: p, Body: []Statement{ownedReturn(ownedVar("value", p))}}
	field := projectedField(ownedVar("record", record), "value", p)
	call := ownedCall("generic_take", p, field)
	call.TypeArguments = []Type{p}
	keep := Function{Name: "Keep", Symbol: "generic_keep", TypeParameters: generic, Parameters: []Value{{Name: "record", Type: record}}, Result: p, Body: []Statement{ownedDeclare("ignored", call), ownedReturn(field)}}
	payload := "copy field retains its complete value\x00after the generic call"
	concrete := RecordType([]RecordField{{"value", TypeString}})
	input := Expression{Op: "record-new", Type: concrete, Fields: []string{"value"}, Arguments: []Expression{{Op: "string-literal", Type: TypeString, Value: hex.EncodeToString([]byte(payload))}}}
	invoke := ownedCall("generic_keep", TypeString, input)
	invoke.TypeArguments = []Type{TypeString}
	m := Module{Version: Version, Memory: MemoryHosted, Name: "generic_field_copy", Entry: "entry", Functions: []Function{take, keep, {Name: "Text", Symbol: "private_text", Result: TypeString, Body: []Statement{ownedReturn(invoke)}}, {Name: "entry", Symbol: "entry", ExportC: true, Result: TypeI64, Body: []Statement{ownedReturn(Expression{Op: "constant", Type: TypeI64, Value: "0"})}}}}
	cpp, err := EmitCPP(m)
	if err != nil {
		t.Fatal(err)
	}
	cpp = append(cpp, []byte("\n#include <iostream>\nint main(){std::cout<<private_text();}\n")...)
	runForeignNativeMatrix(t, cpp, "", []byte(payload))
}
