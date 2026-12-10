package kir

import (
	"strings"
	"testing"
)

func TestAtomicOperationValidationAndEmission(t *testing.T) {
	storage := Expression{Op: "variable", Type: TypeI32, Name: "counter"}
	initial := Expression{Op: "constant", Type: TypeI32, Value: "1"}
	store := Expression{Op: "atomic-store", Type: TypeVoid, Operator: "release", Arguments: []Expression{storage, initial}}
	load := Expression{Op: "atomic-load", Type: TypeI32, Operator: "acquire", Arguments: []Expression{storage}}
	module := Module{Version: Version, Name: "atomics", Entry: "result", Functions: []Function{{
		Name: "Result", Symbol: "result", Result: TypeI32, ExportC: true,
		Body: []Statement{
			{Op: "declare", Name: "counter", Type: TypeI32, Value: &initial},
			{Op: "discard", Value: &store},
			{Op: "return", Value: &load},
		},
	}}}
	encoded, _, err := Encode(module)
	if err != nil {
		t.Fatal(err)
	}
	decoded, err := Decode(encoded)
	if err != nil {
		t.Fatal(err)
	}
	cpp, err := EmitCPP(decoded)
	if err != nil {
		t.Fatal(err)
	}
	for _, fragment := range []string{"std::atomic_ref<T>", ".store(kir_atomic_value, std::memory_order_release)", ".load(std::memory_order_acquire)"} {
		if !strings.Contains(string(cpp), fragment) {
			t.Errorf("expected %q in C++", fragment)
		}
	}
	if _, err := EmitGo(decoded, "sample"); err == nil || !strings.Contains(err.Error(), "atomic operations require C++ output") {
		t.Fatalf("Go emitter got %v", err)
	}
	for _, e := range []Expression{
		{Op: "atomic-load", Type: TypeI32, Operator: "release", Arguments: []Expression{storage}},
		{Op: "atomic-load", Type: TypeI32, Operator: "acquire", Arguments: []Expression{initial}},
		{Op: "atomic-store", Type: TypeVoid, Operator: "acquire", Arguments: []Expression{storage, initial}},
		{Op: "atomic-store", Type: TypeVoid, Operator: "release", Arguments: []Expression{storage}},
		{Op: "atomic-fetch-add", Type: TypeI32, Operator: "unknown", Arguments: []Expression{storage, initial}},
	} {
		if validateAtomicOperation(e) == nil {
			t.Errorf("accepted invalid atomic operation: %+v", e)
		}
	}
	module.Functions[0].Body[0].ReadOnly = true
	if err := Validate(module); err == nil || !strings.Contains(err.Error(), "requires a mutable value binding") {
		t.Fatalf("atomic write into read-only KIR storage got %v", err)
	}
	module.Functions[0].Body[0].ReadOnly = false
	module.Functions[0].Body[2].Value = &Expression{Op: "call", Type: TypeI32, Target: "accept", Arguments: []Expression{storage}}
	parameter := Expression{Op: "variable", Type: TypeI32, Name: "value"}
	module.Functions = append(module.Functions, Function{
		Name: "Accept", Symbol: "accept", Result: TypeI32, Parameters: []Value{{Name: "value", Type: TypeI32}},
		ParameterMinimums: map[string]string{"value": "0"}, Body: []Statement{{Op: "return", Value: &parameter}},
	})
	if err := Validate(module); err == nil || !strings.Contains(err.Error(), "checked integer assignment or parameter invariants") {
		t.Fatalf("atomic write under integer contract checking got %v", err)
	}
}
