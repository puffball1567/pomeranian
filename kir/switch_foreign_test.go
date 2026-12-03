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

func foreignSwitchModule() Module {
	m := foreignVoidModule()
	m.Name = "switch_foreign"
	probe := func(tag uint32, value Expression) Expression {
		return ownedCall("switch_probe", TypeU32, effectConstant(tag), value)
	}
	record := func(a, b Expression) Statement {
		return voidDiscard(ownedCall("v_record", TypeVoid, a, b))
	}
	mark := func(tag uint32) Statement {
		return voidDiscard(ownedCall("v_mark", TypeU32, effectConstant(tag)))
	}
	truth := effectBool(true)
	m.Functions = append(m.Functions, Function{
		Name: "Probe", Symbol: "switch_probe", Result: TypeU32,
		Parameters: []Value{{Name: "tag", Type: TypeU32}, {Name: "value", Type: TypeU32}},
		Body: []Statement{{Op: "switch", Value: &truth, Cases: []SwitchCase{{Default: true, Body: []Statement{
			voidDiscard(ownedCall("v_mark", TypeU32, ownedVar("tag", TypeU32))),
			ownedReturn(ownedVar("value", TypeU32)),
		}}}}},
	})
	seed := ownedVar("seed", TypeU32)
	selected := probe(1, effectBinary("&", TypeU32, seed, effectConstant(3)))
	snapshot := probe(1, seed)
	i := ownedVar("i", TypeU32)
	loopSubject := probe(1, i)
	condition := effectBinary("<", TypeBool, i, effectConstant(4))
	bodies := [][]Statement{
		{{Op: "switch", Value: &selected, Cases: []SwitchCase{
			{Default: true, Fallthrough: true, Body: []Statement{mark(20)}},
			{Values: []Expression{probe(2, effectConstant(0)), probe(3, effectConstant(1))}, Fallthrough: true, Body: []Statement{mark(30)}},
			{Values: []Expression{probe(4, effectConstant(2))}, Body: []Statement{mark(40)}},
		}}},
		{{Op: "switch", Value: &snapshot, Cases: []SwitchCase{
			{Values: []Expression{probe(2, seed), probe(3, seed)}, Body: []Statement{mark(30)}},
			{Default: true, Body: []Statement{mark(40)}},
		}}},
		{{Op: "switch", Value: &snapshot}},
		{{Op: "switch", Value: &snapshot, Cases: []SwitchCase{{Default: true, Body: []Statement{mark(40)}}}}},
		{ownedDeclare("i", effectConstant(0)), {Op: "while", Condition: &condition, Body: []Statement{
			ownedAssign("i", effectBinary("+", TypeU32, i, effectConstant(1))),
			{Op: "switch", Value: &loopSubject, Cases: []SwitchCase{
				{Values: []Expression{probe(2, effectConstant(1))}, Body: []Statement{{Op: "continue"}}},
				{Values: []Expression{probe(3, effectConstant(2))}, Body: []Statement{{Op: "break"}}},
				{Default: true, Body: []Statement{mark(40)}},
			}},
			mark(50),
		}}},
		{record(probe(1, effectConstant(7)), probe(2, effectConstant(8)))},
	}
	for index := range m.Functions {
		if m.Functions[index].Symbol != "v_evaluate" {
			continue
		}
		f := &m.Functions[index]
		f.Body = []Statement{voidDiscard(ownedCall("v_reset", TypeVoid, seed))}
		for mode, body := range bodies {
			matches := effectBinary("==", TypeBool, ownedVar("mode", TypeU32), effectConstant(uint32(mode)))
			f.Body = append(f.Body, Statement{Op: "if", Condition: &matches, Then: body})
		}
		f.Body = append(f.Body, ownedReturn(ownedCall("v_peek", TypeU32)))
	}
	return m
}

func TestSwitchForeignDifferential(t *testing.T) {
	m := foreignSwitchModule()
	encoded, summary, err := Encode(m)
	if err != nil {
		t.Fatal(err)
	}
	m, err = Decode(encoded)
	if err != nil {
		t.Fatal(err)
	}
	if !foreignStatefulFunctions(functionMap(m))["switch_probe"] {
		t.Fatal("stateful call inside case body was missed")
	}
	cpp, err := EmitCPP(m)
	if err != nil {
		t.Fatal(err)
	}
	digest := sha256.Sum256(cpp)
	cpp = append(cpp, []byte("\n#include <cstdio>\nstatic void report(std::uint32_t v){std::printf(\"%u %u %u\\n\",v,void_calls::trace(),void_calls::calls());}\nint main(){report(kir_result());unsigned s,m;while(std::scanf(\"%u %u\",&s,&m)==2)report(v_evaluate(s,m));}\n")...)
	values := []uint32{0, 1, 2, 3, 7, 15, 31, 127, 128, 255, 256, 65535, 65536, 2147483647, 2147483648, 4294967295}
	rng := rand.New(rand.NewSource(9904))
	for i := 0; i < 64; i++ {
		values = append(values, rng.Uint32())
	}
	var input strings.Builder
	for _, value := range values {
		for mode := 0; mode < 6; mode++ {
			fmt.Fprintf(&input, "%d %d\n", value, mode)
		}
	}
	oracle := filepath.Join(t.TempDir(), "oracle")
	ctx, cancel := context.WithTimeout(context.Background(), time.Minute)
	defer cancel()
	if out, err := exec.CommandContext(ctx, "go", "build", "-o", oracle, "testdata/switch_foreign_oracle.go").CombinedOutput(); err != nil {
		t.Fatalf("oracle: %v %s", err, out)
	}
	want, stderr, err := foreignRun(t, oracle, input.String())
	if err != nil || bytes.Count(want, []byte("\n")) != 481 {
		t.Fatalf("oracle count/execution: %v %s", err, stderr)
	}
	runForeignNativeMatrix(t, cpp, input.String(), want, "testdata/void_calls.cpp")
	t.Logf("480 inputs plus entry; state, rolling trace and call count; KIR %s; C++ sha256:%x", summary.Digest, digest)
}
