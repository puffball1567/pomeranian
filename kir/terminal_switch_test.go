package kir

import (
	"bytes"
	"strings"
	"testing"
)

func terminalSwitchModule(element Type, record bool) Module {
	owner := OwnedScalarType(element)
	typ := owner
	payload := Expression{Op: "constant", Type: element, Value: "1"}
	if element == TypeBool {
		payload.Value = "true"
	}
	ctor := ownedNew(payload)
	if record {
		typ = RecordType([]RecordField{{Name: "owner", Type: owner}, {Name: "tag", Type: TypeI64}})
		ctor = Expression{Op: "record-new", Type: typ, Fields: []string{"owner", "tag"}, Arguments: []Expression{ctor, {Op: "constant", Type: TypeI64, Value: "7"}}}
	}
	flag := ownedVar("flag", TypeBool)
	choose := Function{Name: "Choose", Symbol: "choose", Parameters: []Value{{Name: "flag", Type: TypeBool}, {Name: "a", Type: typ}, {Name: "b", Type: typ}}, Result: typ, Body: []Statement{{Op: "switch", Value: &flag, Cases: []SwitchCase{{Values: []Expression{effectBool(true)}, Body: []Statement{ownedReturn(ownedVar("a", typ))}}, {Default: true, Body: []Statement{ownedReturn(ownedVar("b", typ))}}}}}}
	selected := ownedVar("selected", typ)
	if record {
		selected = projectedField(selected, "owner", owner)
	}
	entry := Function{Name: "Entry", Symbol: "entry", ExportC: true, Result: element, Body: []Statement{ownedDeclare("a", ctor), ownedDeclare("b", ctor), ownedDeclare("selected", ownedCall("choose", typ, effectBool(true), ownedVar("a", typ), ownedVar("b", typ))), ownedReturn(ownedRead(selected))}}
	return Module{Version: Version, Name: "terminal_switch", Memory: MemoryHosted, Entry: "entry", Functions: []Function{choose, entry}}
}
func TestTerminalSwitchTransport(t *testing.T) {
	for _, element := range ownedTestTypes {
		for _, record := range []bool{false, true} {
			m := terminalSwitchModule(element, record)
			inferred := InferOwnership(m)
			if inferred.Functions[0].Parameters[1].Ownership != OwnershipConsume || inferred.Functions[0].Parameters[2].Ownership != OwnershipConsume {
				t.Fatal("terminal cases lost consume inference", element, record)
			}
			data, _, err := Encode(m)
			if err != nil {
				t.Fatal(element, record, err)
			}
			decoded, err := Decode(data)
			if err != nil {
				t.Fatal(err)
			}
			again, _, err := Encode(decoded)
			if err != nil || !bytes.Equal(data, again) {
				t.Fatal("terminal transport", err)
			}
			cpp, err := EmitCPP(decoded)
			if err != nil || !strings.Contains(string(cpp), "std::move(") {
				t.Fatal("owner return did not move", err)
			}
		}
	}
}
func TestTerminalSwitchExitClassification(t *testing.T) {
	ret := Statement{Op: "return"}
	cond := ptrExpression(effectBool(true))
	for _, body := range [][]Statement{
		{ret}, {{Op: "block", Body: []Statement{ret}}},
		{{Op: "if", Condition: cond, Then: []Statement{ret}, Else: []Statement{ret}}},
		{{Op: "if", Condition: cond, Then: []Statement{ret}}, ret},
		{{Op: "switch", Value: cond, Cases: []SwitchCase{{Default: true, Body: []Statement{ret}}}}},
		{{Op: "while", Condition: cond}, ret},
	} {
		if !switchCaseReturns(SwitchCase{Body: body}) {
			t.Fatal("complete returns not classified", body)
		}
	}
	for _, body := range [][]Statement{
		nil, {{Op: "break"}}, {{Op: "continue"}}, {{Op: "throw"}}, {{Op: "trap"}},
		{{Op: "if", Condition: cond, Then: []Statement{ret}}},
		{{Op: "if", Condition: cond, Then: []Statement{ret}, Else: []Statement{{Op: "break"}}}},
		{{Op: "while", Condition: cond, Body: []Statement{ret}}},
	} {
		if switchCaseReturns(SwitchCase{Body: body}) {
			t.Fatal("nonreturning path classified", body)
		}
	}
	if switchCaseReturns(SwitchCase{Body: []Statement{ret}, Fallthrough: true}) {
		t.Fatal("fallthrough cannot grant terminal consumption")
	}
}
func TestTerminalSwitchContinuingState(t *testing.T) {
	m := terminalSwitchModule(TypeI64, false)
	choose := &m.Functions[0]
	owner := choose.Result
	a := ownedVar("a", owner)
	b := ownedVar("b", owner)
	choose.Result = TypeI64
	// The returning case consumes a. The default reaches the later read, where
	// a must still be available because that returning path cannot reach it.
	choose.Body[0].Cases[0].Body = []Statement{ownedDeclare("taken", a), ownedReturn(ownedRead(ownedVar("taken", owner)))}
	choose.Body[0].Cases[1].Body = []Statement{{Op: "break"}}
	choose.Body = append(choose.Body, ownedReturn(ownedRead(a)))
	m.Functions[1].Body = []Statement{ownedDeclare("a", ownedNew(Expression{Op: "constant", Type: TypeI64, Value: "1"})), ownedDeclare("b", ownedNew(Expression{Op: "constant", Type: TypeI64, Value: "2"})), ownedReturn(ownedCall("choose", TypeI64, effectBool(false), a, b))}
	if err := Validate(m); err != nil {
		t.Fatal("returning branch polluted continuing state", err)
	}
	choose = &m.Functions[0]
	choose.Body[0].Cases[0].Body = choose.Body[0].Cases[0].Body[:1]
	if err := Validate(m); err == nil || !strings.Contains(err.Error(), "used after consume") {
		t.Fatal("consumption escaped join", err)
	}
}
func TestTerminalSwitchUseAfterMoveAndReferences(t *testing.T) {
	m := terminalSwitchModule(TypeI64, false)
	m.Functions[0].Parameters[1].Ownership = OwnershipBorrow
	if err := Validate(m); err == nil || !strings.Contains(err.Error(), "borrowed value") {
		t.Fatal("terminal return consumed an explicitly borrowed parameter", err)
	}
	m = terminalSwitchModule(TypeI64, false)
	entry := &m.Functions[1]
	entry.Body[3] = ownedReturn(ownedRead(ownedVar("a", OwnedScalarType(TypeI64))))
	if err := Validate(m); err == nil || !strings.Contains(err.Error(), "used after consume") {
		t.Fatal("caller reused consumed argument", err)
	}
	m = terminalSwitchModule(TypeI64, false)
	f := &m.Functions[0]
	view := scalarRefDeclaration("view", scalarRefNew(ownedVar("a", f.Result)))
	f.Body = append([]Statement{view}, f.Body...)
	if err := Validate(m); err == nil || !strings.Contains(err.Error(), "live read-only reference") {
		t.Fatal("terminal return invalidated a live view", err)
	}
}
