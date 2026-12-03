package kir

import (
	"bytes"
	"strings"
	"testing"
)

func voidDiscard(call Expression) Statement { return Statement{Op: "discard", Value: &call} }

func voidModule() Module {
	return Module{Version: Version, Name: "void", Entry: "kir_result", Functions: []Function{
		{Name: "Empty", Symbol: "empty", Result: TypeVoid},
		{Name: "Stop", Symbol: "stop", Result: TypeVoid, Body: []Statement{{Op: "return"}}},
		{Name: "Result", Symbol: "kir_result", ExportC: true, Result: TypeU32, Body: []Statement{
			voidDiscard(ownedCall("empty", TypeVoid)), voidDiscard(ownedCall("stop", TypeVoid)), ownedReturn(effectConstant(42)),
		}},
	}}
}

func TestVoidRoundtripAndTargets(t *testing.T) {
	m := voidModule()
	data, summary, err := Encode(m)
	if err != nil {
		t.Fatal(err)
	}
	decoded, err := Decode(data)
	if err != nil {
		t.Fatal(err)
	}
	again, other, err := Encode(decoded)
	if err != nil || !bytes.Equal(data, again) || other != summary {
		t.Fatal("void roundtrip changed")
	}
	goCode, err := EmitGo(decoded, "generated")
	if err != nil {
		t.Fatal(err)
	}
	cpp, err := EmitCPP(decoded)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Contains(goCode, []byte("func Empty() {")) || bytes.Contains(goCode, []byte("_ = Empty()")) || !bytes.Contains(cpp, []byte("void empty(")) || !bytes.Contains(cpp, []byte("return;")) {
		t.Fatal("void emission is not native")
	}
	runGeneratedGo(t, goCode, "42")
	runGeneratedCPP(t, cpp, "42")
}

func TestVoidRejectsValueContexts(t *testing.T) {
	v := ownedCall("empty", TypeVoid)
	for _, tc := range []struct {
		name string
		edit func(*Module)
	}{
		{"entry", func(m *Module) { m.Entry = "empty"; m.Functions[0].ExportC = true }},
		{"parameter", func(m *Module) { m.Functions[0].Parameters = []Value{{Name: "x", Type: TypeVoid}} }},
		{"local", func(m *Module) { m.Functions[0].Body = []Statement{ownedDeclare("x", v)} }},
		{"value return in void", func(m *Module) { m.Functions[0].Body = []Statement{ownedReturn(effectConstant(1))} }},
		{"void expression return", func(m *Module) { m.Functions[0].Body = []Statement{ownedReturn(v)} }},
		{"bare scalar return", func(m *Module) { m.Functions[2].Body = []Statement{{Op: "return"}} }},
		{"scalar returns void", func(m *Module) { m.Functions[2].Body = []Statement{ownedReturn(v)} }},
		{"argument", func(m *Module) {
			m.Functions[1].Parameters = []Value{{Name: "x", Type: TypeU32}}
			m.Functions[2].Body[0] = voidDiscard(ownedCall("stop", TypeVoid, v))
		}},
		{"void constant", func(m *Module) {
			m.Functions[2].Body[0] = voidDiscard(Expression{Op: "constant", Type: TypeVoid, Value: "0"})
		}},
		{"void variable", func(m *Module) { m.Functions[2].Body[0] = voidDiscard(ownedVar("x", TypeVoid)) }},
		{"void conversion", func(m *Module) {
			m.Functions[2].Body[0] = voidDiscard(Expression{Op: "convert", Type: TypeU32, Target: string(TypeU32), Arguments: []Expression{v}})
		}},
		{"void condition", func(m *Module) { m.Functions[0].Body = []Statement{{Op: "if", Condition: &v}} }},
		{"void binary", func(m *Module) {
			m.Functions[2].Body[0] = voidDiscard(effectBinary("+", TypeU32, v, effectConstant(1)))
		}},
		{"result mismatch", func(m *Module) { m.Functions[2].Body[0] = voidDiscard(ownedCall("empty", TypeU32)) }},
		{"void generic argument", func(m *Module) {
			m.Functions[0].TypeParameters = []TypeParameter{{Name: "T", Constraint: "any"}}
			c := v
			c.TypeArguments = []Type{TypeVoid}
			m.Functions[2].Body[0] = voidDiscard(c)
		}},
		{"unreachable after bare return", func(m *Module) {
			m.Functions[0].Body = []Statement{{Op: "return"}, voidDiscard(ownedCall("stop", TypeVoid))}
		}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			m := voidModule()
			tc.edit(&m)
			if err := Validate(m); err == nil {
				t.Fatal("invalid void program accepted")
			}
			if _, _, err := Encode(m); err == nil {
				t.Fatal("invalid void encoded")
			}
			if _, err := EmitGo(m, "main"); err == nil {
				t.Fatal("invalid void emitted as Go")
			}
			if _, err := EmitCPP(m); err == nil {
				t.Fatal("invalid void emitted as C++")
			}
		})
	}
}

func voidOwnedModule() Module {
	m := Module{Version: Version, Name: "void_owned", Memory: MemoryHosted, Entry: "entry"}
	for _, typ := range ownedTestTypes {
		owner := OwnedScalarType(typ)
		suffix := string(typ)
		x, b := ownedVar("x", owner), ownedVar("branch", TypeBool)
		m.Functions = append(m.Functions,
			Function{Name: "observe_" + suffix, Symbol: "observe_" + suffix, Result: TypeVoid, Parameters: []Value{{Name: "x", Type: owner}}, Body: []Statement{voidDiscard(ownedRead(x)), {Op: "return"}}},
			Function{Name: "dispose_" + suffix, Symbol: "dispose_" + suffix, Result: TypeVoid, Parameters: []Value{{Name: "x", Type: owner}, {Name: "branch", Type: TypeBool}}, Body: []Statement{ownedDeclare("taken", x), {Op: "if", Condition: &b, Then: []Statement{{Op: "return"}}}}},
			Function{Name: "local_" + suffix, Symbol: "local_" + suffix, Result: TypeVoid, Parameters: []Value{{Name: "input", Type: typ}, {Name: "branch", Type: TypeBool}}, Body: []Statement{ownedDeclare("scratch", ownedNew(ownedVar("input", typ))), {Op: "if", Condition: &b, Then: []Statement{{Op: "return"}}}}},
			Function{Name: "scenario_" + suffix, Symbol: "scenario_" + suffix, Result: typ, Parameters: []Value{{Name: "input", Type: typ}, {Name: "other", Type: typ}, {Name: "branch", Type: TypeBool}}, Body: []Statement{
				ownedDeclare("x", ownedNew(ownedVar("input", typ))), voidDiscard(ownedCall("observe_"+suffix, TypeVoid, x)), voidDiscard(ownedCall("dispose_"+suffix, TypeVoid, x, b)),
				voidDiscard(ownedCall("local_"+suffix, TypeVoid, ownedVar("input", typ), b)), ownedDeclare("y", ownedNew(ownedVar("other", typ))), ownedReturn(ownedRead(ownedVar("y", owner))),
			}},
		)
	}
	m.Functions = append(m.Functions, Function{Name: "Result", Symbol: "entry", ExportC: true, Result: TypeU32, Body: []Statement{ownedReturn(effectConstant(0))}})
	return m
}

func TestVoidOwnershipFlow(t *testing.T) {
	m := InferOwnership(voidOwnedModule())
	if m.Functions[0].Parameters[0].Ownership != OwnershipBorrow || m.Functions[1].Parameters[0].Ownership != OwnershipConsume {
		t.Fatal("void result lost borrow/consume inference")
	}
	// A void consume remains observable to ownership validation even though
	// it returns no value. Bare returns must preserve the continuing-path join.
	x := ownedVar("x", OwnedScalarType(TypeBool))
	m.Functions[3].Body[5] = ownedReturn(ownedRead(x))
	if err := Validate(m); err == nil || !strings.Contains(err.Error(), "used after consume") {
		t.Fatalf("void consume lost: %v", err)
	}
	m = voidOwnedModule()
	m.Functions[1].Parameters[0].Ownership = OwnershipBorrow
	if err := Validate(m); err == nil {
		t.Fatal("void callee consumed a borrowed owner")
	}
	m = voidOwnedModule()
	cond := effectBool(false)
	m.Functions[3].Body[2] = Statement{Op: "while", Condition: &cond, Body: []Statement{m.Functions[3].Body[2]}}
	if err := Validate(m); err == nil || !strings.Contains(err.Error(), "ownership backedges") {
		t.Fatalf("void call hid loop ownership: %v", err)
	}
}

func TestVoidOwnedDifferentialAndNativeSafety(t *testing.T) {
	harness := "#define KIR_TEST_MAX_LIVE_ALLOCATIONS 1\n" + ownedCPPHarnessWithCounts(func(Type) string { return "3" })
	runOwnedDifferentialAndNativeSafety(t, voidOwnedModule(), "./testdata/void_owned_oracle.go", harness)
}
