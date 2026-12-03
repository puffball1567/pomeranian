package kir

import (
	"strings"
	"testing"
)

func TestFloatingClassificationValidationAndEmission(t *testing.T) {
	for _, typ := range []Type{TypeF32, TypeF64} {
		for operation, native := range cppFloatingPredicates {
			e := Expression{Op: "float-classify", Type: TypeBool, Operator: operation, Arguments: []Expression{{Op: "variable", Name: "value", Type: typ}}}
			entry := Expression{Op: "constant", Type: TypeBool, Value: "true"}
			m := Module{Version: Version, Name: "classification", Entry: "result", Functions: []Function{
				{Name: "Classify", Symbol: "classify", Parameters: []Value{{Name: "value", Type: typ}}, Result: TypeBool, Body: []Statement{{Op: "return", Value: &e}}},
				{Name: "Result", Symbol: "result", ExportC: true, Result: TypeBool, Body: []Statement{{Op: "return", Value: &entry}}},
			}}
			data, summary, err := Encode(m)
			if err != nil {
				t.Fatal(err)
			}
			decoded, err := Decode(data)
			if err != nil {
				t.Fatal(err)
			}
			_, again, err := Encode(decoded)
			if err != nil || again != summary {
				t.Fatal("classification round trip", err)
			}
			cpp, err := EmitCPP(decoded)
			if err != nil || !strings.Contains(string(cpp), "std::"+native+"(p0)") || !strings.Contains(string(cpp), "#include <cmath>") {
				t.Fatal("missing native classification or floating profile", err)
			}
			if _, err := EmitGo(decoded, "sample"); err == nil {
				t.Fatal("retained Go backend silently accepted floating classification")
			}
		}
	}
	valid := Expression{Op: "float-classify", Type: TypeBool, Operator: "finite", Arguments: []Expression{{Op: "constant", Type: TypeF64, Value: "1.0"}}}
	for name, change := range map[string]func(*Expression){
		"unknown predicate": func(e *Expression) { e.Operator = "unknown" },
		"wrong result":      func(e *Expression) { e.Type = TypeI64 },
		"missing argument":  func(e *Expression) { e.Arguments = nil },
		"extra argument":    func(e *Expression) { e.Arguments = append(e.Arguments, e.Arguments[0]) },
		"integer argument":  func(e *Expression) { e.Arguments[0].Type = TypeI64 },
		"type argument":     func(e *Expression) { e.TypeArguments = []Type{TypeF64} },
	} {
		t.Run(name, func(t *testing.T) {
			bad := valid
			bad.Arguments = append([]Expression(nil), valid.Arguments...)
			change(&bad)
			if validateFloatingClassification(bad) == nil {
				t.Fatal("invalid classification accepted")
			}
		})
	}
	if got := emitCPPFloatingClassification(valid, "next_value()"); strings.Count(got, "next_value()") != 1 {
		t.Fatal("classification duplicated operand evaluation", got)
	}
}
