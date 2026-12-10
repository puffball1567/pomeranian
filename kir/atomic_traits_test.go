package kir

import (
	"strings"
	"testing"
)

func TestAtomicIntegerAndBooleanShapes(t *testing.T) {
	for _, typ := range []Type{TypeI8, TypeU8, TypeI16, TypeU16, TypeI32, TypeU32, TypeI64, TypeU64, TypeBool} {
		for _, op := range []string{"atomic-exchange", "atomic-fetch-add", "atomic-fetch-sub", "atomic-fetch-and", "atomic-fetch-or", "atomic-fetch-xor"} {
			storage := Expression{Op: "variable", Type: typ, Name: "bits"}
			e := Expression{Op: op, Type: typ, Operator: "acq_rel", Arguments: []Expression{storage, storage}}
			wantValid := typ != TypeBool || op == "atomic-exchange"
			if err := validateAtomicOperation(e); (err == nil) != wantValid {
				t.Errorf("%s %s: %v", op, typ, err)
			}
		}
	}
}

func TestAtomicTraitsInStaticAssertions(t *testing.T) {
	lockFree := Expression{Op: "atomic-always-lock-free", Type: TypeBool, TypeArguments: []Type{TypeU8}}
	check := Expression{Op: "static-assert", Type: TypeBool, Arguments: []Expression{lockFree}}
	alignment := Expression{Op: "atomic-required-alignment", Type: TypeI64, TypeArguments: []Type{TypeBool}}
	m := Module{Version: Version, Name: "atomicTraits", Entry: "result", Functions: []Function{{
		Name: "result", Symbol: "result", Result: TypeI64, ExportC: true,
		Body: []Statement{{Op: "discard", Value: &check}, {Op: "return", Value: &alignment}},
	}}}
	encoded, _, err := Encode(m)
	if err != nil {
		t.Fatal(err)
	}
	m, err = Decode(encoded)
	if err != nil {
		t.Fatal(err)
	}
	output, err := EmitCPP(m)
	if err != nil {
		t.Fatal(err)
	}
	for _, expression := range []string{"#include <atomic>", "static_assert(std::atomic_ref<std::uint8_t>::is_always_lock_free", "std::atomic_ref<bool>::required_alignment"} {
		if !strings.Contains(string(output), expression) {
			t.Errorf("emitted C++ is missing %q", expression)
		}
	}
	if _, err := EmitGo(m, "sample"); err == nil || !strings.Contains(err.Error(), "atomic operations require C++ output") {
		t.Fatalf("Go emitter got %v", err)
	}
	if expressionHasForeignEffects(lockFree, nil) || expressionHasForeignEffects(alignment, nil) {
		t.Fatal("atomic trait marked stateful")
	}
	for _, invalid := range []Expression{
		{Op: lockFree.Op, Type: TypeI64, TypeArguments: []Type{TypeU8}},
		{Op: lockFree.Op, Type: TypeBool, TypeArguments: []Type{TypeF32}},
		{Op: lockFree.Op, Type: TypeBool, TypeArguments: []Type{TypeU8, TypeU16}},
		{Op: lockFree.Op, Type: TypeBool, TypeArguments: []Type{TypeU8}, Operator: "relaxed"},
		{Op: alignment.Op, Type: TypeI64, TypeArguments: []Type{TypeI8}, Arguments: []Expression{{Op: "constant", Type: TypeI8, Value: "1"}}},
	} {
		if validateAtomicOperation(invalid) == nil {
			t.Errorf("accepted invalid atomic trait: %+v", invalid)
		}
	}
}
