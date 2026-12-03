package kir

import (
	"strings"
	"testing"
)

func deferredTestModule() Module {
	call := Expression{Op: "call", Target: "cleanup", Type: TypeVoid, Arguments: []Expression{{Op: "constant", Type: TypeI64, Value: "7"}}}
	return Module{Version: Version, Name: "deferred", Entry: "entry", Functions: []Function{
		{Name: "Cleanup", Symbol: "cleanup", Parameters: []Value{{Name: "n", Type: TypeI64}}, Result: TypeVoid, Body: []Statement{{Op: "return"}}},
		{Name: "Entry", Symbol: "entry", ExportC: true, Result: TypeI64, Body: []Statement{{Op: "defer", Value: &call}, ownedReturn(Expression{Op: "constant", Type: TypeI64, Value: "1"})}},
	}}
}

func TestDeferredCallsValidationAndEmission(t *testing.T) {
	m := deferredTestModule()
	data, _, err := Encode(m)
	if err != nil {
		t.Fatal(err)
	}
	if _, err = Decode(data); err != nil {
		t.Fatal(err)
	}
	cpp, err := EmitCPP(m)
	if err != nil {
		t.Fatal(err)
	}
	for _, text := range []string{"class kir_defer_guard final", "~kir_defer_guard() noexcept", "kir_defer_guard(const kir_defer_guard&) = delete", "return kir_defer_guard([kir_snapshot_0 = std::move(kir_snapshot_0)]() noexcept", "cleanup(kir_snapshot_0);"} {
		if !strings.Contains(string(cpp), text) {
			t.Fatal("missing scope-exit lowering", text)
		}
	}
	if strings.Contains(string(cpp), "#include <memory>") || strings.Contains(string(cpp), "#include <functional>") {
		t.Fatal("scalar defer acquired a heap runtime")
	}
	if _, err = EmitGo(m, "main"); err == nil {
		t.Fatal("lexical defer leaked into Go function-exit semantics")
	}
	if !StatementFallsThrough(m.Functions[1].Body[0]) {
		t.Fatal("registration unexpectedly terminates the block")
	}
	// Contextual constants require call-site coercion, not an expression in
	// the lambda capture list. Checked source literals usually arrive typed;
	// constructed KIR must preserve the same valid scalar-call behavior.
	m.Functions[1].Body[0].Value.Arguments[0].Type = TypeConstInt
	cpp, err = EmitCPP(m)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(cpp), "kir_defer_guard([kir_snapshot_0 = std::move(kir_snapshot_0)]() noexcept") {
		t.Fatal("coercion corrupted snapshot capture", string(cpp))
	}
}

func TestDeferredCallsRejections(t *testing.T) {
	for _, mutate := range []func(*Module){
		func(m *Module) { m.Functions[1].Body[0].Value = nil },
		func(m *Module) { m.Functions[1].Body[0].Name = "ignored" },
		func(m *Module) { m.Functions[1].Body[0].Type = TypeI64 },
		func(m *Module) { m.Functions[1].Body[0].Then = []Statement{{Op: "return"}} },
		func(m *Module) { m.Functions[1].Body[0].Value.Target = "absent" },
		func(m *Module) { m.Functions[1].Body[0].Value.Op = "indirect-call" },
		func(m *Module) { m.Functions[1].Body[0].Value.Type = TypeI64 },
		func(m *Module) { m.Functions[1].Body[0].Value.Arguments = nil },
		func(m *Module) { m.Functions[0].Throws = true },
		func(m *Module) { m.Functions[0].Parameters[0].Type = TypeString },
		func(m *Module) { m.Functions[0].Parameters[0].Type = ScalarRefType(TypeI64) },
	} {
		m := deferredTestModule()
		mutate(&m)
		if err := Validate(m); err == nil {
			t.Fatal("malformed/unsafe deferred call accepted")
		}
	}
	// Independently recomputed effects reject a forged nonthrowing callee too.
	m := deferredTestModule()
	m.Memory = MemoryHosted
	m.Functions[0].Body = []Statement{{Op: "throw", Value: &Expression{Op: "constant", Type: TypeI64, Value: "1"}}}
	if err := Validate(m); err == nil {
		t.Fatal("deferred exception hidden by false Throws metadata")
	}
}
