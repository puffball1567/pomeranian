package kir

import (
	"fmt"
	"strings"
	"testing"
)

func ownedBranchReturnModule() Module {
	m := Module{Version: Version, Name: "branch_return", Memory: MemoryHosted, Entry: "entry"}
	for _, typ := range ownedTestTypes {
		owner := OwnedScalarType(typ)
		x := ownedVar("x", owner)
		input, other, branch := ownedVar("input", typ), ownedVar("other", typ), ownedVar("branch", TypeBool)
		zero := Expression{Op: "constant", Type: typ, Value: "0"}
		if typ == TypeBool {
			zero.Value = "false"
		}
		isZero := Expression{Op: "binary", Type: TypeBool, Operator: "==", Arguments: []Expression{input, zero}}
		params := []Value{{Name: "input", Type: typ}, {Name: "other", Type: typ}, {Name: "branch", Type: TypeBool}}
		choose := "choose_" + string(typ)
		m.Functions = append(m.Functions, Function{Name: choose, Symbol: choose, Parameters: params, Result: owner, Body: []Statement{
			ownedDeclare("x", ownedNew(input)),
			{Op: "if", Condition: &branch, Then: []Statement{
				{Op: "if", Condition: &isZero,
					Then: []Statement{ownedDeclare("y", x), ownedReturn(ownedVar("y", owner))},
					Else: []Statement{ownedDeclare("replacement", ownedNew(other)), ownedReturn(ownedVar("replacement", owner))}},
			}},
			// x was consumed only on a path that already returned.
			ownedReturn(x),
		}})
		scenario := "scenario_" + string(typ)
		m.Functions = append(m.Functions, Function{Name: scenario, Symbol: scenario, Parameters: params, Result: typ,
			Body: []Statement{ownedReturn(ownedRead(ownedCall(choose, owner, input, other, branch)))}})
	}
	m.Functions = append(m.Functions, Function{Name: "Result", Symbol: "entry", ExportC: true, Result: TypeU32,
		Body: []Statement{ownedReturn(Expression{Op: "constant", Type: TypeU32, Value: "0"})}})
	return m
}

func TestOwnedBranchReturnDifferentialAndNativeSafety(t *testing.T) {
	harness := ownedCPPHarnessWithCounts(func(typ Type) string {
		if typ == TypeBool {
			return "c != 0 && a != 0 ? 2 : 1"
		}
		return fmt.Sprintf("c != 0 && kir_cast<%s>(a) != 0 ? 2 : 1", cppType(typ))
	})
	runOwnedDifferentialAndNativeSafety(t, ownedBranchReturnModule(), "./testdata/owned_return_oracle.go", harness)
}

func TestBranchReturnValidationAndLivePathOwnership(t *testing.T) {
	owner := OwnedScalarType(TypeU32)
	x := ownedVar("x", owner)
	cond := Expression{Op: "constant", Type: TypeBool, Value: "true"}
	one := Expression{Op: "constant", Type: TypeU32, Value: "1"}
	ret := ownedReturn(one)
	for _, test := range []struct {
		name string
		body []Statement
		want string
	}{
		{"missing other return", []Statement{{Op: "if", Condition: &cond, Then: []Statement{ret}}}, "lacks a final return"},
		{"after two returning branches", []Statement{{Op: "if", Condition: &cond, Then: []Statement{ret}, Else: []Statement{ret}}, ret}, "follows return"},
		{"after nested return", []Statement{{Op: "if", Condition: &cond, Then: []Statement{ret, ret}}, ret}, "return must be final"},
		{"moved on surviving path", []Statement{ownedDeclare("x", ownedNew(one)), {Op: "if", Condition: &cond, Then: []Statement{ret}, Else: []Statement{ownedDeclare("y", x)}}, ownedReturn(ownedRead(x))}, "used after consume"},
		{"wrong branch result", []Statement{{Op: "if", Condition: &cond, Then: []Statement{ownedReturn(cond)}}, ret}, "cannot return"},
	} {
		t.Run(test.name, func(t *testing.T) {
			m := smallOwnedModule()
			m.Functions[3].Body = test.body
			if err := Validate(m); err == nil || !strings.Contains(err.Error(), test.want) {
				t.Fatalf("error=%v, want %s", err, test.want)
			}
			if _, err := EmitGo(m, "generated"); err == nil {
				t.Fatal("Go bypassed validation")
			}
			if _, err := EmitCPP(m); err == nil {
				t.Fatal("C++ bypassed validation")
			}
		})
	}
	// A returning then or else path is excluded symmetrically. A nested join
	// with one surviving consumed path must still reject subsequent use.
	for _, swap := range []bool{false, true} {
		m := smallOwnedModule()
		consumeAndReturn := []Statement{ownedDeclare("y", x), ret}
		stmt := Statement{Op: "if", Condition: &cond, Then: consumeAndReturn}
		if swap {
			stmt.Then, stmt.Else = nil, consumeAndReturn
		}
		m.Functions[3].Body = []Statement{ownedDeclare("x", ownedNew(one)), stmt, ownedReturn(ownedRead(x))}
		if err := Validate(m); err != nil {
			t.Fatalf("swap=%v: %v", swap, err)
		}
		inner := Statement{Op: "if", Condition: &cond, Then: []Statement{ret}, Else: []Statement{ownedDeclare("y", x)}}
		stmt = Statement{Op: "if", Condition: &cond, Then: []Statement{inner}}
		if swap {
			stmt.Then, stmt.Else = nil, []Statement{inner}
		}
		m.Functions[3].Body[1] = stmt
		if err := Validate(m); err == nil || !strings.Contains(err.Error(), "used after consume") {
			t.Fatalf("nested swap=%v: %v", swap, err)
		}
	}
}
