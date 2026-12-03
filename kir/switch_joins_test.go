package kir

import (
	"bytes"
	"strings"
	"testing"
)

func switchJoinModule(element Type, record bool) Module {
	m := terminalSwitchModule(element, record)
	f := &m.Functions[0]
	typ := f.Result
	fresh := *m.Functions[1].Body[0].Value
	f.Body[0].Cases[0].Body = []Statement{ownedDeclare("taken", ownedVar("a", typ)), ownedAssign("a", fresh), {Op: "break"}}
	f.Body[0].Cases[1].Body = []Statement{ownedAssign("a", fresh), {Op: "break"}}
	f.Body = append(f.Body, ownedReturn(ownedVar("a", typ)))
	return m
}
func TestSwitchJoinsTransport(t *testing.T) {
	for _, element := range ownedTestTypes {
		for _, record := range []bool{false, true} {
			m := switchJoinModule(element, record)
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
				t.Fatal("switch join transport", err)
			}
			if _, err := EmitCPP(decoded); err != nil {
				t.Fatal(err)
			}
		}
	}
}
func stateJoinModule(s Statement) Module {
	t := OwnedScalarType(TypeI64)
	p := ownedVar("p", t)
	return Module{Version: Version, Name: "switch_states", Memory: MemoryHosted, Entry: "entry", Functions: []Function{{Name: "Entry", Symbol: "entry", ExportC: true, Result: TypeI64, Body: []Statement{ownedDeclare("p", ownedNew(Expression{Op: "constant", Type: TypeI64, Value: "1"})), s, ownedReturn(ownedRead(p))}}}}
}
func TestSwitchJoinsExitStates(t *testing.T) {
	owner := OwnedScalarType(TypeI64)
	p := ownedVar("p", owner)
	fresh := ownedNew(Expression{Op: "constant", Type: TypeI64, Value: "9"})
	move := ownedDeclare("taken", p)
	reset := ownedAssign("p", fresh)
	br := Statement{Op: "break"}
	flag := ptrExpression(effectBool(true))
	zero := Expression{Op: "constant", Type: TypeI64, Value: "0"}
	for _, tc := range []struct {
		name string
		body []Statement
		bad  bool
	}{
		{"normal move", []Statement{move}, true},
		{"move then reset", []Statement{move, reset}, false},
		{"break before reset", []Statement{{Op: "if", Condition: flag, Then: []Statement{move, br}}, reset}, true},
		{"return before reset", []Statement{{Op: "if", Condition: flag, Then: []Statement{move, ownedReturn(zero)}}, reset}, false},
		{"nested block break", []Statement{{Op: "block", Body: []Statement{move, br}}}, true},
		{"loop consumes own break", []Statement{move, {Op: "while", Condition: ptrExpression(effectBool(false)), Body: []Statement{br}}, reset}, false},
		{"nested switch consumes own break", []Statement{move, {Op: "switch", Value: &zero, Cases: []SwitchCase{{Default: true, Body: []Statement{br}}}}, reset}, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			m := stateJoinModule(Statement{Op: "switch", Value: &zero, Cases: []SwitchCase{{Default: true, Body: tc.body}}})
			err := Validate(m)
			if tc.bad {
				if err == nil || !strings.Contains(err.Error(), "used after consume") {
					t.Fatal(err)
				}
			} else if err != nil {
				t.Fatal(err)
			}
		})
	}
}
func TestSwitchJoinsFallthroughAndLabels(t *testing.T) {
	owner := OwnedScalarType(TypeI64)
	p := ownedVar("p", owner)
	zero := Expression{Op: "constant", Type: TypeI64, Value: "0"}
	fresh := ownedNew(zero)
	s := Statement{Op: "switch", Value: &zero, Cases: []SwitchCase{{Values: []Expression{zero}, Body: []Statement{ownedDeclare("taken", p)}, Fallthrough: true}, {Values: []Expression{ownedRead(p)}, Body: []Statement{ownedAssign("p", fresh)}}, {Default: true, Body: []Statement{ownedAssign("p", fresh)}}}}
	m := stateJoinModule(s)
	if err := Validate(m); err != nil {
		t.Fatal("labels must use pre-dispatch state; body reset joins live", err)
	}
	m.Functions[0].Body[1].Cases[1].Body = []Statement{ownedDiscard(ownedRead(p))}
	if err := Validate(m); err == nil || !strings.Contains(err.Error(), "used after consume") {
		t.Fatal("direct entry hid moved fallthrough", err)
	}
}
func TestSwitchJoinsDefaultAndReinitialization(t *testing.T) {
	m := switchJoinModule(TypeI64, false)
	f := &m.Functions[0]
	typ := f.Result
	fresh := *m.Functions[1].Body[0].Value
	f.Body[0].Cases[0].Body = []Statement{ownedAssign("a", fresh)}
	f.Body[0].Cases[1].Body = []Statement{ownedAssign("a", fresh)}
	f.Body = append([]Statement{ownedDeclare("before", ownedVar("a", typ))}, f.Body...)
	if err := Validate(m); err != nil {
		t.Fatal("all entries reinitialize prior move", err)
	}
	f = &m.Functions[0]
	f.Body[1].Cases = f.Body[1].Cases[:1]
	if err := Validate(m); err == nil || !strings.Contains(err.Error(), "used after consume") {
		t.Fatal("missing default lost no-match state", err)
	}
}
func TestSwitchJoinsConditionalConsumptionWithoutContinuation(t *testing.T) {
	owner := OwnedScalarType(TypeI64)
	p := ownedVar("p", owner)
	zero := Expression{Op: "constant", Type: TypeI64, Value: "0"}
	flag := ptrExpression(effectBool(true))
	s := Statement{Op: "switch", Value: &zero, Cases: []SwitchCase{{Default: true, Body: []Statement{{Op: "if", Condition: flag, Then: []Statement{ownedDeclare("taken", p), ownedReturn(zero)}}}}}}
	if err := Validate(stateJoinModule(s)); err != nil {
		t.Fatal("conditional returning path must not poison continuation", err)
	}
}

func TestSwitchJoinsAlternativeConsumingReturn(t *testing.T) {
	owner := OwnedScalarType(TypeI64)
	p := ownedVar("p", owner)
	zero := Expression{Op: "constant", Type: TypeI64, Value: "0"}
	s := Statement{Op: "switch", Value: &zero, Cases: []SwitchCase{
		{Values: []Expression{zero}, Body: []Statement{ownedDeclare("taken", p), ownedAssign("p", ownedNew(zero)), {Op: "break"}}},
		{Default: true, Body: []Statement{{Op: "if", Condition: ptrExpression(effectBool(true)), Then: []Statement{ownedDeclare("moved", p), ownedReturn(zero)}}, ownedAssign("p", ownedNew(zero)), {Op: "break"}}},
	}}
	if err := Validate(stateJoinModule(s)); err != nil {
		t.Fatal("mutually exclusive moves and return-path exclusion", err)
	}
}
