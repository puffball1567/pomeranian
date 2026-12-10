package kir

import (
	"strings"
	"testing"
)

func TestAtomicCompareExchangeAndFenceValidation(t *testing.T) {
	storage := Expression{Op: "variable", Type: TypeU64, Name: "cell"}
	initial := Expression{Op: "constant", Type: TypeU64, Value: "42"}
	cas := Expression{
		Op: "atomic-compare-exchange", Operator: "relaxed", Value: "seq_cst",
		Type:      RecordType([]RecordField{{"exchanged", TypeBool}, {"observed", TypeU64}}),
		Arguments: []Expression{storage, initial, initial},
	}
	threadFence := Expression{Op: "atomic-thread-fence", Type: TypeVoid, Operator: "release"}
	signalFence := Expression{Op: "atomic-signal-fence", Type: TypeVoid, Operator: "seq_cst"}
	observed := Expression{Op: "record-field", Name: "observed", Type: TypeU64, Arguments: []Expression{cas}}
	module := Module{Version: Version, Name: "compare_exchange", Entry: "result", Functions: []Function{{
		Name: "Result", Symbol: "result", Result: TypeU64, ExportC: true,
		Body: []Statement{
			{Op: "declare", Name: "cell", Type: TypeU64, Value: &initial},
			{Op: "discard", Value: &threadFence},
			{Op: "discard", Value: &signalFence},
			{Op: "return", Value: &observed},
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
	for _, fragment := range []string{
		"std::atomic_thread_fence(std::memory_order_release)", "std::atomic_signal_fence(std::memory_order_seq_cst)",
		".compare_exchange_strong(kir_atomic_expected, kir_atomic_desired, std::memory_order_relaxed, std::memory_order_seq_cst)",
		"return {kir_atomic_exchanged, kir_atomic_expected}",
	} {
		if !strings.Contains(string(cpp), fragment) {
			t.Errorf("expected %q in C++", fragment)
		}
	}
	for _, op := range []string{"atomic-compare-exchange", "atomic-compare-exchange-weak"} {
		for _, success := range []string{"relaxed", "acquire", "release", "acq_rel", "seq_cst"} {
			for _, failure := range []string{"relaxed", "acquire", "release", "acq_rel", "seq_cst", ""} {
				test := cas
				test.Op, test.Operator, test.Value = op, success, failure
				allowed := failure == "relaxed" || failure == "acquire" || failure == "seq_cst"
				if err := validateAtomicOperation(test); (err == nil) != allowed {
					t.Errorf("%s orders %s/%s: %v", op, success, failure, err)
				}
			}
		}
	}
	for _, invalid := range []Expression{
		{Op: "atomic-thread-fence", Type: TypeVoid, Operator: "unknown"},
		{Op: "atomic-thread-fence", Type: TypeBool, Operator: "acquire"},
		{Op: "atomic-signal-fence", Type: TypeVoid, Operator: "seq_cst", Arguments: []Expression{storage}},
		{Op: "atomic-signal-fence", Type: TypeVoid, Operator: "seq_cst", Value: "relaxed"},
		{Op: cas.Op, Type: TypeBool, Operator: cas.Operator, Value: cas.Value, Arguments: cas.Arguments},
		{Op: cas.Op, Type: cas.Type, Operator: cas.Operator, Value: cas.Value, Arguments: cas.Arguments[:2]},
	} {
		if validateAtomicOperation(invalid) == nil {
			t.Errorf("accepted invalid atomic operation: %+v", invalid)
		}
	}
	module.Functions[0].Body = []Statement{{Op: "discard", Value: &signalFence}, {Op: "return", Value: &initial}}
	if _, err := EmitGo(module, "fence"); err == nil || !strings.Contains(err.Error(), "atomic operations require C++ output") {
		t.Fatalf("fence-only module reached the Go emitter: %v", err)
	}
}
