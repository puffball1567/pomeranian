package kir

import (
	"strings"
	"testing"
)

func TestTextProcessingContracts(t *testing.T) {
	text := Expression{Op: "string-literal", Type: TypeString, Value: "6100ff"}
	for _, op := range []string{"string-trim-ascii", "string-trim-ascii-start", "string-trim-ascii-end", "string-split", "string-split-n", "string-join"} {
		e := Expression{Op: op, Type: TypeString, Arguments: []Expression{text}}
		if op == "string-split" || op == "string-split-n" {
			e.Type = DynamicArrayType(TypeString)
			e.Arguments = append(e.Arguments, text)
		}
		if op == "string-split-n" {
			e.Arguments = append(e.Arguments, Expression{Op: "constant", Type: TypeI64, Value: "-1"})
		}
		if op == "string-join" {
			e.Arguments = []Expression{{Op: "dynamic-new", Type: DynamicArrayType(TypeString), Arguments: []Expression{text}}, text}
		}
		t.Run(op, func(t *testing.T) {
			if err := validateTextProcessing(e); err != nil {
				t.Fatal(err)
			}
			m := testRecordModule()
			m.Memory = MemoryHosted
			m.Functions[0].Body = []Statement{ownedReturn(Expression{Op: "constant", Type: TypeI64, Value: "42"})}
			m.Functions = append(m.Functions, Function{Name: "text", Symbol: "text", Result: e.Type, Body: []Statement{ownedReturn(e)}})
			data, _, err := Encode(m)
			if err != nil {
				t.Fatal(err)
			}
			decoded, err := Decode(data)
			if err != nil {
				t.Fatal(err)
			}
			if _, err := EmitCPP(decoded); err != nil {
				t.Fatal(err)
			}
			for _, mutate := range []func(*Expression){
				func(e *Expression) { e.Arguments = nil }, func(e *Expression) { e.Type = TypeBool },
				func(e *Expression) { e.Name = "extra" }, func(e *Expression) { e.Target = "extra" }, func(e *Expression) { e.Value = "extra" },
				func(e *Expression) { e.Operator = "+" }, func(e *Expression) { e.Intrinsic = "extra" }, func(e *Expression) { e.Fields = []string{"extra"} },
				func(e *Expression) { e.TypeArguments = []Type{TypeString} },
				func(e *Expression) {
					e.Arguments = append([]Expression{}, e.Arguments...)
					e.Arguments[0].Type = TypeBool
				},
			} {
				bad := e
				mutate(&bad)
				if validateTextProcessing(bad) == nil {
					t.Fatal("malformed text operation accepted", bad)
				}
			}
			for i := 1; i < len(e.Arguments); i++ {
				bad := e
				bad.Arguments = append([]Expression{}, e.Arguments...)
				bad.Arguments[i].Type = TypeBool
				if validateTextProcessing(bad) == nil {
					t.Fatal("forged separator/limit type accepted", op, i)
				}
			}
		})
	}
}

func TestTextProcessingReceiverSnapshots(t *testing.T) {
	for _, receiver := range []Type{TypeString, ArrayType(2, TypeString), DynamicArrayType(TypeString)} {
		op := "string-split-n"
		if receiver != TypeString {
			op = "string-join"
		}
		args := []Expression{{Op: "variable", Type: receiver, Name: "input"}, {Op: "variable", Type: TypeString, Name: "separator"}}
		emitted := []string{"input", "separator"}
		if op == "string-split-n" {
			args = append(args, Expression{Op: "constant", Type: TypeI64, Value: "2"})
			emitted = append(emitted, "2")
		}
		e := Expression{Op: op, Arguments: args, Type: TypeString}
		if code := emitCPPTextProcessing(e, emitted); !strings.Contains(code, "const auto& kir_text_0 = input;") {
			t.Fatal(code)
		}
		for _, later := range []string{"call", "indirect-call", "optional-call", "future-operation"} {
			e.Arguments[len(args)-1].Op = later
			code := emitCPPTextProcessing(e, emitted)
			if !strings.Contains(code, "const auto kir_text_0 = input;") {
				t.Fatal("receiver was not snapshotted before later effect", code)
			}
			if needsCPPSequencing(e, map[string]bool{}) {
				t.Fatal("text operation staged twice")
			}
		}
	}
}

func TestTextProcessingPreludeSelection(t *testing.T) {
	m := testRecordModule()
	m.Memory = MemoryHosted
	m.Functions[0].Body = []Statement{ownedReturn(Expression{Op: "string-len", Type: TypeI64, Arguments: []Expression{{Op: "string-literal", Type: TypeString, Value: "61"}}})}
	code, err := EmitCPP(m)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(code), "kir_text_split") {
		t.Fatal("unused text-processing helpers emitted")
	}
	text := Expression{Op: "string-trim-ascii", Type: TypeString, Arguments: []Expression{{Op: "string-literal", Type: TypeString, Value: "206120"}}}
	m.Functions = append(m.Functions, Function{Name: "text", Symbol: "text", Result: TypeString, Body: []Statement{ownedReturn(text)}})
	code, err = EmitCPP(m)
	if err != nil || !strings.Contains(string(code), "kir_text_trim_ascii") {
		t.Fatal("required text-processing helpers missing", err)
	}
}
