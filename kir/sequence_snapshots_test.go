package kir

import (
	"strings"
	"testing"
)

func TestSequenceSnapshotContracts(t *testing.T) {
	packet := RecordType([]RecordField{{"text", TypeString}, {"values", DynamicArrayType(TypeI64)}})
	for _, source := range []Type{TypeString, ArrayType(0, TypeString), ArrayType(3, TypeI64), DynamicArrayType(TypeBool), DynamicArrayType(packet), ArrayType(2, FunctionType([]Type{TypeI64}, TypeVoid))} {
		for _, op := range []string{"sequence-keys", "sequence-values", "sequence-entries"} {
			element := TypeU8
			if source != TypeString {
				_, element, _ = ArrayInfo(source)
				if element == "" {
					element, _ = DynamicArrayInfo(source)
				}
			}
			if op == "sequence-keys" {
				element = TypeI64
			} else if op == "sequence-entries" {
				element = sequenceEntryType(element)
			}
			e := Expression{Op: op, Type: DynamicArrayType(element), Arguments: []Expression{ownedVar("input", source)}}
			f := Function{Name: "Snapshot", Symbol: "snapshot", Parameters: []Value{{Name: "input", Type: source}}, Result: e.Type, Body: []Statement{ownedReturn(e)}}
			if err := validateSequenceSnapshot(f, e); err != nil {
				t.Fatal(source, op, err)
			}
			m := testRecordModule()
			m.Memory = MemoryHosted
			m.Functions[0].Body = []Statement{ownedReturn(Expression{Op: "constant", Type: TypeI64, Value: "42"})}
			m.Functions = append(m.Functions, f)
			data, _, err := Encode(m)
			if err != nil {
				t.Fatal(err)
			}
			m, err = Decode(data)
			if err != nil {
				t.Fatal(err)
			}
			if _, err := EmitCPP(m); err != nil {
				t.Fatal(err)
			}
			for _, change := range []func(*Expression){
				func(e *Expression) { e.Name = "extra" }, func(e *Expression) { e.Target = "extra" }, func(e *Expression) { e.Value = "extra" }, func(e *Expression) { e.Operator = "+" },
				func(e *Expression) { e.Intrinsic = "extra" }, func(e *Expression) { e.Fields = []string{"index"} }, func(e *Expression) { e.TypeArguments = []Type{source} },
				func(e *Expression) { e.Type = DynamicArrayType(TypeF64) }, func(e *Expression) { e.Arguments = nil },
				func(e *Expression) {
					e.Arguments = append([]Expression{}, e.Arguments...)
					e.Arguments[0].Type = TypeI64
				},
			} {
				bad := e
				change(&bad)
				if validateSequenceSnapshot(f, bad) == nil {
					t.Fatal("malformed snapshot accepted", bad)
				}
			}
		}
	}
	param := Type("parameter:T")
	f := Function{TypeParameters: []TypeParameter{{Name: "T", Constraint: "comparable"}}}
	e := Expression{Op: "sequence-values", Type: DynamicArrayType(param), Arguments: []Expression{ownedVar("input", DynamicArrayType(param))}}
	if err := validateSequenceSnapshot(f, e); err != nil {
		t.Fatal(err)
	}
	f.TypeParameters[0].Constraint = ""
	if validateSequenceSnapshot(f, e) == nil {
		t.Fatal("unconstrained copy accepted")
	}
}

func TestSequenceSnapshotStaging(t *testing.T) {
	for _, source := range []Type{TypeString, ArrayType(3, TypeI64), DynamicArrayType(TypeString)} {
		e := Expression{Op: "sequence-values", Type: DynamicArrayType(TypeI64), Arguments: []Expression{ownedVar("input", source)}}
		code := emitCPPSequenceSnapshot(e, []string{"input"})
		if !strings.Contains(code, "const auto& kir_snapshot_input = input;") {
			t.Fatal(code)
		}
		e.Arguments[0].Op = "call"
		code = emitCPPSequenceSnapshot(e, []string{"Build()"})
		if strings.Count(code, "Build()") != 1 {
			t.Fatal(code)
		}
		if needsCPPSequencing(e, map[string]bool{}) {
			t.Fatal("snapshot staged twice")
		}
	}
}

func TestSequenceSnapshotPreludeSelection(t *testing.T) {
	m := testRecordModule()
	code, err := EmitCPP(m)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(code), "kir_sequence_snapshot") {
		t.Fatal("unused snapshot helper emitted")
	}
	m.Memory = MemoryHosted
	source := DynamicArrayType(TypeI64)
	value := Expression{Op: "sequence-values", Type: source, Arguments: []Expression{{Op: "dynamic-new", Type: source}}}
	m.Functions = append(m.Functions, Function{Name: "Values", Symbol: "values", Result: source, Body: []Statement{ownedReturn(value)}})
	code, err = EmitCPP(m)
	if err != nil || !strings.Contains(string(code), "kir_sequence_snapshot") {
		t.Fatal("snapshot helper missing", err)
	}
}
