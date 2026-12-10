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

func foreignVoidModule() Module {
	m := Module{Version: Version, Name: "void_foreign", Memory: MemoryHosted, Entry: "kir_result"}
	for _, spec := range []struct {
		name  string
		typ   Type
		arity int
	}{{"reset", TypeVoid, 1}, {"record", TypeVoid, 2}, {"mark", TypeU32, 1}, {"peek", TypeU32, 0}} {
		f := Function{Name: "Foreign_" + spec.name, Symbol: "v_" + spec.name, Result: spec.typ, ForeignCPP: &ForeignCPP{Header: "void_calls.hpp", Symbol: "void_calls::" + spec.name, Effects: "stateful", NoThrow: true, Safety: "trusted", TrustReason: "Independent scalar/void test library; not koichiro-verified."}}
		for i := 0; i < spec.arity; i++ {
			f.Parameters = append(f.Parameters, Value{Name: fmt.Sprint("p", i), Type: TypeU32})
		}
		m.Functions = append(m.Functions, f)
	}
	record := func(a, b Expression) Statement { return voidDiscard(ownedCall("v_record", TypeVoid, a, b)) }
	mark := func(n uint32) Expression { return ownedCall("v_mark", TypeU32, effectConstant(n)) }
	a, b, early := ownedVar("a", TypeU32), ownedVar("b", TypeU32), ownedVar("early", TypeBool)
	m.Functions = append(m.Functions, Function{Name: "Worker", Symbol: "v_worker", Result: TypeVoid, Parameters: []Value{{Name: "a", Type: TypeU32}, {Name: "b", Type: TypeU32}, {Name: "early", Type: TypeBool}}, Body: []Statement{record(a, b), {Op: "if", Condition: &early, Then: []Statement{{Op: "return"}}}, record(b, a)}})
	n := ownedVar("n", TypeU32)
	zero := effectBinary("==", TypeBool, n, effectConstant(0))
	m.Functions = append(m.Functions, Function{Name: "Countdown", Symbol: "v_countdown", Result: TypeVoid, Parameters: []Value{{Name: "n", Type: TypeU32}}, Body: []Statement{{Op: "if", Condition: &zero, Then: []Statement{{Op: "return"}}}, record(n, effectConstant(9)), voidDiscard(ownedCall("v_countdown", TypeVoid, effectBinary("-", TypeU32, n, effectConstant(1))))}})
	i, seed := ownedVar("i", TypeU32), ownedVar("seed", TypeU32)
	cond := effectBinary("<", TypeBool, i, effectConstant(4))
	worker := func(a, b Expression, early bool) Statement {
		return voidDiscard(ownedCall("v_worker", TypeVoid, a, b, effectBool(early)))
	}
	bodies := [][]Statement{
		{record(seed, effectConstant(1))},
		{record(mark(1), mark(2))},
		{worker(mark(1), mark(2), true)},
		{worker(mark(1), mark(2), false)},
		{ownedDeclare("i", effectConstant(0)), {Op: "while", Condition: &cond, Body: []Statement{ownedAssign("i", effectBinary("+", TypeU32, i, effectConstant(1))), record(i, seed), {Op: "continue"}}}},
		{voidDiscard(ownedCall("v_countdown", TypeVoid, effectBinary("&", TypeU32, seed, effectConstant(3))))},
		{voidDiscard(ownedCall("v_mark", TypeU32, mark(1)))},
		{worker(effectConstant(7), effectConstant(8), true), worker(effectConstant(9), effectConstant(10), false)},
	}
	f := Function{Name: "Evaluate", Symbol: "v_evaluate", Result: TypeU32, Parameters: []Value{{Name: "seed", Type: TypeU32}, {Name: "mode", Type: TypeU32}}, Body: []Statement{voidDiscard(ownedCall("v_reset", TypeVoid, seed))}}
	for mode, body := range bodies {
		cond := effectBinary("==", TypeBool, ownedVar("mode", TypeU32), effectConstant(uint32(mode)))
		f.Body = append(f.Body, Statement{Op: "if", Condition: &cond, Then: body})
	}
	f.Body = append(f.Body, ownedReturn(ownedCall("v_peek", TypeU32)))
	m.Functions = append(m.Functions, f, Function{Name: "Result", Symbol: m.Entry, ExportC: true, Result: TypeU32, Body: []Statement{ownedReturn(ownedCall("v_evaluate", TypeU32, effectConstant(7), effectConstant(2)))}})
	return m
}

func TestVoidForeignDifferential(t *testing.T) {
	m := foreignVoidModule()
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
		t.Fatal("void foreign roundtrip changed")
	}
	if _, err := EmitGo(m, "main"); err == nil || !strings.Contains(err.Error(), "C ABI") {
		t.Fatal("Go foreign boundary lost")
	}
	cpp, err := EmitCPP(m)
	if err != nil {
		t.Fatal(err)
	}
	digest := sha256.Sum256(cpp)
	if !bytes.Contains(cpp, []byte("noexcept -> void")) || !bytes.Contains(cpp, []byte("using kir_target_type = void (*)(")) {
		t.Fatal("missing void signature/argument sequencing")
	}
	cpp = append(cpp, []byte("\n#include <cstdio>\nstatic void report(std::uint32_t v){std::printf(\"%u %u %u\\n\",v,void_calls::trace(),void_calls::calls());}\nint main(){report(kir_result());unsigned s,m;while(std::scanf(\"%u %u\",&s,&m)==2)report(v_evaluate(s,m));}\n")...)
	values := []uint32{0, 1, 2, 3, 7, 15, 31, 127, 128, 255, 256, 65535, 65536, 2147483647, 2147483648, 4294967295}
	rng := rand.New(rand.NewSource(9903))
	for i := 0; i < 64; i++ {
		values = append(values, rng.Uint32())
	}
	var input strings.Builder
	for _, v := range values {
		for mode := 0; mode < 8; mode++ {
			fmt.Fprintf(&input, "%d %d\n", v, mode)
		}
	}
	oracle := filepath.Join(t.TempDir(), "oracle")
	ctx, cancel := context.WithTimeout(context.Background(), time.Minute)
	defer cancel()
	if out, err := exec.CommandContext(ctx, "go", "build", "-o", oracle, "testdata/void_calls_oracle.go").CombinedOutput(); err != nil {
		t.Fatalf("oracle: %v %s", err, out)
	}
	want, stderr, err := foreignRun(t, oracle, input.String())
	if err != nil {
		t.Fatalf("oracle: %v %s", err, stderr)
	}
	if bytes.Count(want, []byte("\n")) != 641 {
		t.Fatal("oracle input count mismatch")
	}
	runForeignNativeMatrix(t, cpp, input.String(), want, "testdata/void_calls.cpp")
	t.Logf("640 inputs plus entry; state, rolling trace and call count; KIR %s; C++ sha256:%x", summary.Digest, digest)
}
