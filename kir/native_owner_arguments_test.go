package kir

import (
	"strings"
	"testing"
)

func TestNativeOwnerArgumentsStaging(t *testing.T) {
	typ := NativeObjectType("native.hpp", "Native")
	fresh := ownedCall("fresh", typ)
	for _, arg := range []Expression{fresh, ownedCall("pass", typ, fresh), selectValue(effectBool(true), ownedVar("a", typ), fresh)} {
		if !nativeOwnerRValue(arg) {
			t.Fatal("native rvalue rejected", arg.Op)
		}
		for _, mode := range []OwnershipMode{OwnershipBorrow, OwnershipBorrowMut, OwnershipConsume} {
			fs := map[string]Function{"fresh": {Symbol: "fresh", Result: typ}, "pass": {Symbol: "pass", Parameters: []Value{{Name: "p", Type: typ, Ownership: OwnershipConsume}}, Result: typ}, "use": {Symbol: "use", Parameters: []Value{{Name: "p", Type: typ, Ownership: mode}, {Name: "n", Type: TypeI64}}, Result: TypeI64}, "step": {Symbol: "step", Result: TypeI64}}
			e := ownedCall("use", TypeI64, arg, ownedCall("step", TypeI64))
			if !cppStableOwnerCallArguments(e, fs) {
				t.Fatal("native argument profile rejected", arg.Op, mode)
			}
			code, err := emitCPPExpressionWithEffects(e, map[string]string{"a": "source"}, fs, map[string]bool{"step": true})
			if err != nil || !strings.Contains(code, "auto kir_ordered0 =") || !strings.Contains(code, "auto& kir_operand0 = kir_ordered0;") {
				t.Fatal("temporary not anchored", err, code)
			}
			if strings.Contains(code, "return use(std::move(kir_operand0)") != (mode == OwnershipConsume) {
				t.Fatal("native temporary final mode", mode, code)
			}
			flow := ownershipFlow{types: map[string]Type{"a": typ}, modes: map[string]OwnershipMode{}, moved: map[string]bool{}, readOnly: map[string]bool{}, references: map[string]referenceOrigins{}}
			if err := validateOwnershipValue(e, &flow, fs); err != nil {
				t.Fatal("temporary ownership flow", mode, err)
			}
			if flow.moved["a"] != (arg.Op == "select") {
				t.Fatal("selection lost source transfer", flow.moved)
			}
		}
	}
}
func TestNativeOwnerArgumentsBoundaries(t *testing.T) {
	typ := NativeObjectType("native.hpp", "Native")
	fresh := ownedCall("fresh", typ)
	for _, a := range []Expression{ownedVar("ref", ScalarRefType(TypeI64)), ownedVar("shared", SharedBoxType(TypeI64)), ownedVar("channel", ChannelType(TypeI64)), ownedVar("task", TaskType(TypeI64))} {
		if nativeOwnerRValue(ownedCall("fresh", typ, a)) {
			t.Fatal("unproved resource lifetime admitted", a.Type)
		}
	}
	for _, targ := range []Type{typ, ParameterType("T"), ArrayType(0, typ)} {
		bad := fresh
		bad.TypeArguments = []Type{targ}
		if nativeOwnerRValue(bad) {
			t.Fatal("unclosed/resource generic argument admitted", targ)
		}
	}
	fs := map[string]Function{"use": {Symbol: "use", TypeParameters: []TypeParameter{{Name: "T"}}, Parameters: []Value{{Name: "p", Type: typ, Ownership: OwnershipBorrowMut}}, Result: TypeI64}}
	e := ownedCall("use", TypeI64, fresh)
	e.TypeArguments = []Type{ParameterType("T")}
	flow := ownershipFlow{types: map[string]Type{}, modes: map[string]OwnershipMode{}, moved: map[string]bool{}, readOnly: map[string]bool{}, references: map[string]referenceOrigins{}}
	if err := validateOwnershipValue(e, &flow, fs); err == nil || !strings.Contains(err.Error(), "concrete staged") {
		t.Fatal("unmaterialized symbolic call admitted", err)
	}
}
