package kir

import (
	"strings"
	"testing"
)

func ownedScopeModule() Module {
	m := Module{Version: Version, Name: "scope", Memory: MemoryHosted, Entry: "entry"}
	for _, typ := range ownedTestTypes {
		owner := OwnedScalarType(typ)
		input, other, branch := ownedVar("input", typ), ownedVar("other", typ), ownedVar("branch", TypeBool)
		scratch := ownedVar("scratch", owner)
		m.Functions = append(m.Functions, Function{Name: "scenario_" + string(typ), Symbol: "scenario_" + string(typ), Result: typ,
			Parameters: []Value{{Name: "input", Type: typ}, {Name: "other", Type: typ}, {Name: "branch", Type: TypeBool}},
			Body: []Statement{
				ownedDeclare("x", ownedNew(input)), ownedDeclare("first", input),
				{Op: "block", Body: []Statement{ownedDeclare("scratch", ownedNew(other)), ownedAssign("first", ownedRead(scratch))}},
				{Op: "block", Body: []Statement{
					ownedDeclare("scratch", ownedNew(ownedVar("first", typ))),
					{Op: "if", Condition: &branch, Then: []Statement{ownedReturn(ownedRead(scratch))}},
				}},
				ownedReturn(ownedRead(ownedVar("x", owner))),
			},
		})
	}
	m.Functions = append(m.Functions, Function{Name: "Result", Symbol: "entry", ExportC: true, Result: TypeU32,
		Body: []Statement{ownedReturn(Expression{Op: "constant", Type: TypeU32, Value: "0"})}})
	return m
}

func TestOwnedScopeDifferentialAndNativeSafety(t *testing.T) {
	// Three allocations overall, but the first scratch must die before the
	// second is allocated. Early return must also release both remaining owners.
	harness := "#define KIR_TEST_MAX_LIVE_ALLOCATIONS 2\n" + ownedCPPHarnessWithCounts(func(Type) string { return "3" })
	runOwnedDifferentialAndNativeSafety(t, ownedScopeModule(), "./testdata/owned_scope_oracle.go", harness)
}

func TestBlockValidationAndOwnership(t *testing.T) {
	one := Expression{Op: "constant", Type: TypeU32, Value: "1"}
	ret := ownedReturn(one)
	x := ownedVar("x", OwnedScalarType(TypeU32))
	for _, tc := range []struct {
		name string
		body []Statement
		want string
	}{
		{"non-block body", []Statement{{Op: "return", Value: &one, Body: []Statement{ret}}}, "non-block"},
		{"unrelated fields", []Statement{{Op: "block", Name: "oops", Body: []Statement{ret}}}, "unrelated fields"},
		{"local escape", []Statement{{Op: "block", Body: []Statement{ownedDeclare("local", one)}}, ownedReturn(ownedVar("local", TypeU32))}, "local"},
		{"moved in block", []Statement{ownedDeclare("x", ownedNew(one)), {Op: "block", Body: []Statement{ownedDeclare("y", x)}}, ownedReturn(ownedRead(x))}, "used after consume"},
		{"after returning block", []Statement{{Op: "block", Body: []Statement{ret}}, ret}, "follows return"},
		{"no return", []Statement{{Op: "block", Body: []Statement{ownedDeclare("local", one)}}}, "lacks a final return"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			m := smallOwnedModule()
			m.Functions[3].Body = tc.body
			if err := Validate(m); err == nil || !strings.Contains(err.Error(), tc.want) {
				t.Fatalf("error=%v, want %q", err, tc.want)
			}
			if _, err := EmitGo(m, "generated"); err == nil {
				t.Fatal("Go bypassed validation")
			}
			if _, err := EmitCPP(m); err == nil {
				t.Fatal("C++ bypassed validation")
			}
		})
	}
	m := Module{Version: Version, Name: "hidden_owner", Entry: "entry", Functions: []Function{
		{Name: "Result", Symbol: "entry", ExportC: true, Result: TypeU32, Body: []Statement{
			{Op: "block", Body: []Statement{ownedDeclare("hidden", ownedNew(one))}}, ret,
		}},
	}}
	if err := Validate(m); err == nil || !strings.Contains(err.Error(), "requires memory policy hosted") {
		t.Fatal("owners hidden in blocks bypassed memory policy")
	}
}

func TestBlockOwnershipInferenceAndSummary(t *testing.T) {
	m := smallOwnedModule()
	for i := range m.Functions {
		m.Functions[i].Body = []Statement{{Op: "block", Body: m.Functions[i].Body}}
	}
	encoded, summary, err := Encode(m)
	if err != nil {
		t.Fatal(err)
	}
	if summary.StatementCount != 10 {
		t.Fatalf("nested statement count: %d", summary.StatementCount)
	}
	decoded, err := Decode(encoded)
	if err != nil {
		t.Fatal(err)
	}
	for i, want := range []OwnershipMode{OwnershipBorrow, OwnershipConsume, OwnershipConsume} {
		if got := decoded.Functions[i].Parameters[0].Ownership; got != want {
			t.Fatalf("function %d mode=%s, want %s", i, got, want)
		}
	}
	m.Functions[1].Parameters[0].Ownership = OwnershipBorrow
	if err := Validate(m); err == nil || !strings.Contains(err.Error(), "cannot be consumed") {
		t.Fatalf("borrow consumed inside block: %v", err)
	}
}
