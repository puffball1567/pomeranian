package kir

import (
	"bytes"
	"strings"
	"testing"
)

func nativeResultModule() Module {
	m := nativeObjectModule()
	owner := m.Functions[0].Result
	m.Functions[0].ForeignCPP.ObjectOperation = "factory"
	m.Functions[0].ForeignCPP.Symbol = "native_fixture::make"
	m.Functions[0].Parameters = []Value{{Name: "seed", Type: TypeI64}}
	m.Functions[1].Result = owner
	m.Functions[1].ForeignCPP.Symbol = "copy"
	m.Functions[2].Result = owner
	m.Functions[2].ForeignCPP.Symbol = "next"
	m.Functions[2].ForeignCPP.ReceiverQualifier = "&&"
	m.Functions[4].Body = []Statement{ownedDeclare("a", ownedCall("create", owner, Expression{Op: "constant", Type: TypeI64, Value: "1"})), ownedDeclare("b", ownedCall("read", owner, ownedVar("a", owner))), ownedDeclare("c", ownedCall("add", owner, ownedVar("b", owner), Expression{Op: "constant", Type: TypeI64, Value: "2"})), ownedReturn(Expression{Op: "constant", Type: TypeI64, Value: "42"})}
	return m
}
func TestNativeOwnerResults(t *testing.T) {
	m := nativeResultModule()
	data, _, err := Encode(m)
	if err != nil {
		t.Fatal(err)
	}
	n, err := Decode(data)
	if err != nil {
		t.Fatal(err)
	}
	again, _, err := Encode(n)
	if err != nil || !bytes.Equal(data, again) {
		t.Fatal("native owner result transport", err)
	}
	cpp, err := EmitCPP(n)
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"native_fixture::Counter (*)(std::int64_t) noexcept", "::from_result([&]() noexcept -> native_fixture::Counter", "native_fixture::Counter (native_fixture::Counter::*)() const noexcept", "std::move(p0.get()).*method", "value(std::forward<F>(factory)())"} {
		if !strings.Contains(string(cpp), want) {
			t.Fatal("missing native result", want)
		}
	}
	if got := n.Functions[2].Parameters[0].Ownership; got != OwnershipConsume {
		t.Fatal("rvalue result receiver must consume", got)
	}
	if _, err := EmitGo(n, "generated"); err == nil {
		t.Fatal("native result escaped C++ profile")
	}
}
func TestNativeOwnerResultGuards(t *testing.T) {
	for _, mutate := range []func(*Module){
		func(m *Module) { m.Functions[0].Result = TypeI64 },
		func(m *Module) { m.Functions[0].ForeignCPP.Symbol = "api::make<T>" },
		func(m *Module) { m.Functions[0].ForeignCPP.NoEscape = false },
		func(m *Module) { m.Functions[0].ForeignCPP.ReceiverQualifier = "&&" },
		func(m *Module) { m.Functions[0].ForeignCPP.LanguageLinkage = "c" },
		func(m *Module) { m.Functions[0].ForeignCPP.Effects = "pure" },
		func(m *Module) { m.Functions[0].ForeignCPP.ResultPassing = "ref" },
	} {
		m := nativeResultModule()
		mutate(&m)
		if err := Validate(m); err == nil {
			t.Fatal("invalid native result")
		}
	}
	m := nativeResultModule()
	owner := m.Functions[0].Result
	m.Functions[4].Body = []Statement{ownedDeclare("a", ownedCall("create", owner, Expression{Op: "constant", Type: TypeI64, Value: "1"})), ownedDeclare("b", ownedCall("add", owner, ownedVar("a", owner), Expression{Op: "constant", Type: TypeI64, Value: "1"})), ownedDeclare("c", ownedCall("read", owner, ownedVar("a", owner))), ownedReturn(Expression{Op: "constant", Type: TypeI64, Value: "0"})}
	if err := Validate(m); err == nil {
		t.Fatal("native result revived consumed receiver")
	}
}

func TestNativeOwnerResultReplacement(t *testing.T) {
	for _, target := range []string{"read", "add", "pass"} {
		m := nativeResultModule()
		owner := m.Functions[0].Result
		args := []Expression{ownedVar("a", owner)}
		if target == "add" {
			args = append(args, Expression{Op: "constant", Type: TypeI64, Value: "2"})
		}
		m.Functions[4].Body = []Statement{ownedDeclare("a", ownedCall("create", owner, Expression{Op: "constant", Type: TypeI64, Value: "1"})), ownedAssign("a", ownedCall(target, owner, args...)), ownedReturn(Expression{Op: "constant", Type: TypeI64, Value: "0"})}
		if err := Validate(m); err != nil {
			t.Fatal("distinct owner result replacement", target, err)
		}
		m.Functions[4].Body[1] = ownedAssign("a", ownedVar("a", owner))
		if err := Validate(m); err == nil {
			t.Fatal("direct native self-move allowed")
		}
	}
}
