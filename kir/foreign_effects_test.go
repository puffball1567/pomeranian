package kir

import (
	"bytes"
	"context"
	"crypto/sha256"
	"fmt"
	"math/rand"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func effectConstant(n uint32) Expression {
	return Expression{Op: "constant", Type: TypeU32, Value: fmt.Sprint(n)}
}
func effectBinary(op string, typ Type, a, b Expression) Expression {
	return Expression{Op: "binary", Type: typ, Operator: op, Arguments: []Expression{a, b}}
}
func effectCall(name string, args ...Expression) Expression {
	return ownedCall("effect_"+name, TypeU32, args...)
}
func effectBool(value bool) Expression {
	return Expression{Op: "constant", Type: TypeBool, Value: fmt.Sprint(value)}
}
func effectPredicate(n uint32) Expression {
	return ownedCall("effect_predicate", TypeBool, effectConstant(n))
}
func effectChoice(condition Expression) []Statement {
	return []Statement{{Op: "if", Condition: &condition, Then: []Statement{ownedReturn(effectConstant(1))}, Else: []Statement{ownedReturn(effectConstant(0))}}}
}

func foreignEffectsModule() Module {
	m := Module{Version: Version, Name: "foreign_effects", Entry: "kir_result", Memory: MemoryHosted}
	for _, spec := range []struct {
		name    string
		result  Type
		arity   int
		effects string
	}{
		{"reset", TypeU32, 1, "stateful"}, {"step", TypeU32, 1, "stateful"}, {"predicate", TypeBool, 1, "stateful"}, {"combine", TypeU32, 2, "pure"}, {"peek", TypeU32, 0, "stateful"},
	} {
		f := Function{Name: spec.name, Symbol: "effect_" + spec.name, Result: spec.result, ForeignCPP: &ForeignCPP{Header: "foreign_effects.hpp", Symbol: "foreign_effects::" + spec.name, Effects: spec.effects, NoThrow: true, Safety: "trusted", TrustReason: "Handwritten state/trace fixture; not koichiro-verified."}}
		for i := 0; i < spec.arity; i++ {
			f.Parameters = append(f.Parameters, Value{Name: fmt.Sprintf("a%d", i), Type: TypeU32})
		}
		m.Functions = append(m.Functions, f)
	}
	tag := ownedVar("tag", TypeU32)
	m.Functions = append(m.Functions, Function{Name: "Helper", Symbol: "effect_helper", Result: TypeU32, Parameters: []Value{{Name: "tag", Type: TypeU32}}, Body: []Statement{ownedReturn(effectCall("step", tag))}})
	depth := ownedVar("depth", TypeU32)
	zeroDepth := effectBinary("==", TypeBool, depth, effectConstant(0))
	m.Functions = append(m.Functions, Function{Name: "Recursive", Symbol: "effect_recursive", Result: TypeU32, Parameters: []Value{{Name: "depth", Type: TypeU32}}, Body: []Statement{
		{Op: "if", Condition: &zeroDepth, Then: []Statement{ownedReturn(effectCall("helper", effectConstant(9)))}},
		ownedReturn(effectCall("combine", effectCall("helper", depth), effectCall("recursive", effectBinary("-", TypeU32, depth, effectConstant(1))))),
	}})
	step := func(n uint32) Expression { return effectCall("step", effectConstant(n)) }
	combine := func(a, b Expression) Expression { return effectCall("combine", a, b) }
	boolMode := func(op string, a, b Expression) []Statement { return effectChoice(effectBinary(op, TypeBool, a, b)) }
	i, sum, x := ownedVar("i", TypeU32), ownedVar("sum", TypeU32), ownedVar("x", TypeU32)
	condition := effectBinary("&&", TypeBool, effectBinary("<", TypeBool, i, effectConstant(6)), effectBinary("<", TypeBool, effectBinary("&", TypeU32, step(1), effectConstant(7)), effectConstant(3)))
	skip := effectBinary("==", TypeBool, i, effectConstant(2))
	discard := combine(step(1), step(2))
	narrow := Expression{Op: "convert", Type: TypeU8, Target: string(TypeU8), Arguments: []Expression{effectBinary("-", TypeU32, step(1), step(2))}}
	widen := Expression{Op: "convert", Type: TypeU32, Target: string(TypeU32), Arguments: []Expression{narrow}}
	modes := [][]Statement{
		{ownedReturn(combine(step(1), step(2)))},
		{ownedReturn(effectBinary("-", TypeU32, step(3), step(4)))},
		boolMode("<", step(1), step(2)),
		boolMode("&&", effectPredicate(1), effectPredicate(2)),
		boolMode("||", effectPredicate(1), effectPredicate(2)),
		{ownedReturn(combine(combine(step(1), step(2)), step(3)))},
		{ownedReturn(combine(effectCall("helper", effectConstant(4)), effectCall("helper", effectConstant(5))))},
		{ownedReturn(combine(effectCall("recursive", effectConstant(2)), effectCall("recursive", effectConstant(3))))},
		{ownedDeclare("i", effectConstant(0)), ownedDeclare("sum", effectConstant(0)), {Op: "while", Condition: &condition, Body: []Statement{
			ownedAssign("i", effectBinary("+", TypeU32, i, effectConstant(1))), {Op: "if", Condition: &skip, Then: []Statement{{Op: "continue"}}}, ownedAssign("sum", effectBinary("+", TypeU32, sum, step(7))),
		}}, ownedReturn(sum)},
		{ownedDeclare("x", effectBinary("+", TypeU32, step(1), step(2))), ownedAssign("x", combine(x, effectCall("step", x))), ownedReturn(x)},
		{{Op: "discard", Value: &discard}, ownedReturn(effectCall("peek"))},
		{ownedReturn(widen)},
		boolMode("&&", effectBool(false), effectPredicate(1)),
		boolMode("||", effectBool(true), effectPredicate(1)),
		{ownedReturn(Expression{Op: "unary", Type: TypeU32, Operator: "-", Arguments: []Expression{step(1)}})},
		{ownedReturn(effectBinary("<<", TypeU32, step(1), effectBinary("&", TypeU32, step(2), effectConstant(31))))},
	}
	reset := effectCall("reset", ownedVar("seed", TypeU32))
	evaluate := Function{Name: "Evaluate", Symbol: "effect_evaluate", Result: TypeU32, Parameters: []Value{{Name: "seed", Type: TypeU32}, {Name: "mode", Type: TypeU32}}, Body: []Statement{{Op: "discard", Value: &reset}}}
	for n, body := range modes {
		condition := effectBinary("==", TypeBool, ownedVar("mode", TypeU32), effectConstant(uint32(n)))
		evaluate.Body = append(evaluate.Body, Statement{Op: "if", Condition: &condition, Then: body})
	}
	evaluate.Body = append(evaluate.Body, ownedReturn(effectConstant(0)))
	m.Functions = append(m.Functions, evaluate, Function{Name: "Result", Symbol: m.Entry, ExportC: true, Result: TypeU32, Body: []Statement{ownedReturn(effectCall("evaluate", effectConstant(1), effectConstant(0)))}})
	return m
}

func TestForeignEffectsAnalysis(t *testing.T) {
	m := foreignEffectsModule()
	a := Function{Name: "CycleA", Symbol: "cycle_a", Result: TypeU32, Body: []Statement{ownedReturn(ownedCall("cycle_b", TypeU32))}}
	b := Function{Name: "CycleB", Symbol: "cycle_b", Result: TypeU32, Body: []Statement{ownedDeclare("unused", effectCall("step", effectConstant(1))), ownedReturn(ownedCall("cycle_a", TypeU32))}}
	m.Functions = append(m.Functions, a, b)
	for iteration := 0; iteration < 2; iteration++ {
		effects := foreignStatefulFunctions(functionMap(m))
		for _, symbol := range []string{"effect_step", "effect_peek", "effect_helper", "effect_recursive", "effect_evaluate", "kir_result", "cycle_a", "cycle_b"} {
			if !effects[symbol] {
				t.Fatalf("effect lost at %s", symbol)
			}
		}
		if effects["effect_combine"] {
			t.Fatal("pure function spuriously stateful")
		}
		for i, j := 0, len(m.Functions)-1; i < j; i, j = i+1, j-1 {
			m.Functions[i], m.Functions[j] = m.Functions[j], m.Functions[i]
		}
	}
}

func TestForeignEffectsOwnershipBoundary(t *testing.T) {
	for _, hidden := range []bool{false, true} {
		m := foreignEffectsModule()
		owner := ownedNew(effectConstant(1))
		var value Expression
		if hidden {
			value = effectCall("combine", ownedRead(owner), effectCall("step", effectConstant(1)))
		} else {
			m.Functions = append(m.Functions, Function{Name: "Take", Symbol: "take", Result: TypeU32, Parameters: []Value{{Name: "owner", Type: OwnedScalarType(TypeU32)}, {Name: "value", Type: TypeU32}}, Body: []Statement{ownedReturn(ownedVar("value", TypeU32))}})
			value = ownedCall("take", TypeU32, owner, effectCall("step", effectConstant(1)))
		}
		for i := range m.Functions {
			if m.Functions[i].Symbol == m.Entry {
				m.Functions[i].Body = []Statement{ownedReturn(value)}
			}
		}
		if err := Validate(m); err != nil {
			t.Fatalf("hidden=%v: independent owner sequencing rejected: %v", hidden, err)
		}
		if _, _, err := Encode(m); err != nil {
			t.Fatal("encode independent owner sequencing", err)
		}
		if _, err := EmitCPP(m); err != nil {
			t.Fatal("emit independent owner sequencing", err)
		}
		// The same owner use alongside an actually pure declaration is still
		// supported; unrelated stateful imports do not ban ordinary ownership.
		value.Arguments[1] = effectCall("combine", effectConstant(1), effectConstant(2))
		if err := Validate(m); err != nil {
			t.Fatalf("pure sibling rejected: %v", err)
		}
	}
}

func TestForeignEffectsGenericBoundary(t *testing.T) {
	for _, hidden := range []bool{false, true} {
		m := foreignEffectsModule()
		generic := []TypeParameter{{Name: "T", Constraint: "any"}}
		callee := Function{Name: "Generic", Symbol: "generic", TypeParameters: generic, Result: TypeU32, Body: []Statement{ownedReturn(effectConstant(0))}}
		caller := Function{Name: "GenericCaller", Symbol: "generic_caller", TypeParameters: generic, Result: TypeU32}
		var expression Expression
		if hidden {
			call := ownedCall("generic", TypeU32)
			call.TypeArguments = []Type{ParameterType("T")}
			expression = effectCall("combine", call, effectCall("step", effectConstant(1)))
		} else {
			callee.Parameters = []Value{{Name: "x", Type: ParameterType("T")}, {Name: "y", Type: TypeU32}}
			caller.Parameters = []Value{{Name: "x", Type: ParameterType("T")}}
			expression = ownedCall("generic", TypeU32, ownedVar("x", ParameterType("T")), effectCall("step", effectConstant(1)))
			expression.TypeArguments = []Type{ParameterType("T")}
		}
		caller.Body = []Statement{ownedReturn(expression)}
		m.Functions = append(m.Functions, callee, caller)
		if err := Validate(m); err == nil || !strings.Contains(err.Error(), "scalar argument trees") {
			t.Fatalf("hidden=%v: %v", hidden, err)
		}
		if _, _, err := Encode(m); err == nil {
			t.Fatal("encoded generic sequencing")
		}
		if _, err := EmitCPP(m); err == nil {
			t.Fatal("emitted generic sequencing")
		}
	}
}

func TestForeignEffectsDifferential(t *testing.T) {
	m := foreignEffectsModule()
	encoded, summary, err := Encode(m)
	if err != nil {
		t.Fatal(err)
	}
	m, err = Decode(encoded)
	if err != nil {
		t.Fatal(err)
	}
	again, other, err := Encode(m)
	if err != nil || !bytes.Equal(encoded, again) || summary != other {
		t.Fatal("stateful roundtrip changed")
	}
	cpp, err := EmitCPP(m)
	if err != nil {
		t.Fatal(err)
	}
	digest := sha256.Sum256(cpp)
	if !bytes.Contains(cpp, []byte("auto kir_arg0")) {
		t.Fatal("missing scalar sequencing")
	}
	cpp = append(cpp, []byte(`
#include <cstdio>
static void report(std::uint32_t value) {
  std::printf("%u %u %u %u\n",value,foreign_effects::peek(),foreign_effects::trace_value(),foreign_effects::calls_value());
}
int main(){report(kir_result());unsigned seed,mode;while(std::scanf("%u %u",&seed,&mode)==2)report(effect_evaluate(seed,mode));}
`)...)
	values := []uint32{0, 1, 2, 3, 7, 15, 31, 127, 128, 255, 256, 65535, 65536, 2147483647, 2147483648, 4294967295}
	rng := rand.New(rand.NewSource(9902))
	for i := 0; i < 64; i++ {
		values = append(values, rng.Uint32())
	}
	var input strings.Builder
	for _, v := range values {
		for mode := 0; mode < 16; mode++ {
			fmt.Fprintf(&input, "%d %d\n", v, mode)
		}
	}
	dir := t.TempDir()
	oracle := filepath.Join(dir, "oracle")
	ctx, cancel := context.WithTimeout(context.Background(), time.Minute)
	defer cancel()
	if out, err := exec.CommandContext(ctx, "go", "build", "-o", oracle, "testdata/foreign_effects_oracle.go").CombinedOutput(); err != nil {
		t.Fatalf("Go build: %v %s", err, out)
	}
	want, stderr, err := foreignRun(t, oracle, input.String())
	if err != nil {
		t.Fatalf("Go oracle: %v %s", err, stderr)
	}
	if bytes.Count(want, []byte("\n")) != 1281 {
		t.Fatal("oracle case count mismatch")
	}
	runForeignNativeMatrix(t, cpp, input.String(), want, "testdata/foreign_effects.cpp")
	t.Logf("1280 inputs plus entry probe; return value, state, trace and call count; KIR %s; C++ sha256:%x", summary.Digest, digest)
}
