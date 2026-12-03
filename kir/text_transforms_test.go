package kir

import (
	"strings"
	"testing"
)

func TestTextTransformContracts(t *testing.T) {
	text := Expression{Op: "string-literal", Type: TypeString, Value: "4100ff7a"}
	for _, op := range []string{"string-lower-ascii", "string-upper-ascii", "string-strip-prefix", "string-strip-suffix", "string-cut", "string-cut-last"} {
		e := Expression{Op: op, Type: TypeString, Arguments: []Expression{text}}
		if op != "string-lower-ascii" && op != "string-upper-ascii" {
			e.Arguments = append(e.Arguments, text)
		}
		if op == "string-cut" || op == "string-cut-last" {
			e.Type = textCutType()
		}
		t.Run(op, func(t *testing.T) {
			if err := validateTextTransform(e); err != nil {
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
			for _, change := range []func(*Expression){
				func(e *Expression) { e.Name = "extra" }, func(e *Expression) { e.Target = "extra" }, func(e *Expression) { e.Operator = "+" },
				func(e *Expression) { e.Intrinsic = "extra" }, func(e *Expression) { e.Value = "extra" }, func(e *Expression) { e.Fields = []string{"found"} },
				func(e *Expression) { e.TypeArguments = []Type{TypeString} }, func(e *Expression) { e.Type = TypeBool }, func(e *Expression) { e.Arguments = nil },
				func(e *Expression) { e.Arguments = append(append([]Expression{}, e.Arguments...), text) },
			} {
				bad := e
				change(&bad)
				if validateTextTransform(bad) == nil {
					t.Fatal("malformed transform accepted", bad)
				}
			}
			for i := range e.Arguments {
				bad := e
				bad.Arguments = append([]Expression{}, e.Arguments...)
				bad.Arguments[i].Type = TypeI64
				if validateTextTransform(bad) == nil {
					t.Fatal("non-string operand accepted", i)
				}
			}
			if op == "string-cut" || op == "string-cut-last" {
				bad := e
				bad.Type = RecordType([]RecordField{{"found", TypeBool}, {"before", TypeString}})
				if validateTextTransform(bad) == nil {
					t.Fatal("incomplete cut record accepted")
				}
			}
		})
	}
}

func TestTextTransformSequencing(t *testing.T) {
	for _, op := range []string{"string-strip-prefix", "string-strip-suffix", "string-cut", "string-cut-last"} {
		e := Expression{Op: op, Type: TypeString, Arguments: []Expression{{Op: "variable", Type: TypeString, Name: "input"}, {Op: "string-literal", Type: TypeString}}}
		if op == "string-cut" || op == "string-cut-last" {
			e.Type = textCutType()
		}
		if code := emitCPPTextTransform(e, []string{"input", "separator"}); !strings.Contains(code, "const auto& kir_text_0 = input;") {
			t.Fatal(code)
		}
		for _, later := range []string{"call", "indirect-call", "optional-call", "future-operation"} {
			e.Arguments[1].Op = later
			code := emitCPPTextTransform(e, []string{"input", "mutate()"})
			if !strings.Contains(code, "const auto kir_text_0 = input;") {
				t.Fatal("receiver not snapshotted before effect", code)
			}
			if strings.Index(code, "input;") > strings.Index(code, "mutate()") || strings.Count(code, "mutate()") != 1 {
				t.Fatal("operand order/count changed", code)
			}
			if needsCPPSequencing(e, map[string]bool{}) {
				t.Fatal("transform staged twice")
			}
		}
	}
}

func TestTextTransformPreludeSelection(t *testing.T) {
	m := testRecordModule()
	m.Memory = MemoryHosted
	m.Functions[0].Body = []Statement{ownedReturn(Expression{Op: "string-len", Type: TypeI64, Arguments: []Expression{{Op: "string-literal", Type: TypeString, Value: "61"}}})}
	code, err := EmitCPP(m)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(code), "kir_text_ascii_case") {
		t.Fatal("unused transform helper emitted")
	}
	m.Functions = append(m.Functions, Function{Name: "lower", Symbol: "lower", Result: TypeString, Body: []Statement{ownedReturn(Expression{Op: "string-lower-ascii", Type: TypeString, Arguments: []Expression{{Op: "string-literal", Type: TypeString, Value: "4161"}}})}})
	code, err = EmitCPP(m)
	if err != nil || !strings.Contains(string(code), "kir_text_ascii_case") {
		t.Fatal("required transform helper missing", err)
	}
}
