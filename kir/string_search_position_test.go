package kir

import (
	"strings"
	"testing"
)

func TestStringSearchPositionContract(t *testing.T) {
	literal := Expression{Op: "string-literal", Type: TypeString, Value: "616261"}
	position := func(value string) Expression {
		return Expression{Op: "constant", Type: TypeI64, Value: value}
	}
	for _, op := range []string{"string-find", "string-find-last", "string-includes", "string-prefix", "string-suffix"} {
		result := TypeBool
		if op == "string-find" || op == "string-find-last" {
			result = TypeI64
		}
		for _, arguments := range [][]Expression{{literal, literal}, {literal, literal, position("-1")}} {
			e := Expression{Op: op, Type: result, Arguments: arguments}
			if err := validateStringExpression(e); err != nil {
				t.Fatal(err)
			}
			m := testRecordModule()
			m.Memory = MemoryHosted
			m.Functions[0].Result = result
			m.Functions[0].Body = []Statement{ownedReturn(e)}
			if _, err := EmitCPP(m); err != nil {
				t.Fatal(err)
			}
			m.Memory = ""
			if Validate(m) == nil {
				t.Fatal("implicit hosted memory")
			}
		}
		for _, wrong := range []Type{TypeBool, TypeString, TypeU64, TypeI32} {
			e := Expression{Op: op, Type: result, Arguments: []Expression{literal, literal, {Type: wrong}}}
			if validateStringExpression(e) == nil {
				t.Fatalf("accepted %s position %s", op, wrong)
			}
		}
		for _, args := range [][]Expression{nil, {literal}, {literal, literal, position("0"), position("0")}} {
			if validateStringExpression(Expression{Op: op, Type: result, Arguments: args}) == nil {
				t.Fatal("arity")
			}
		}
		for _, edit := range []func(*Expression){func(e *Expression) { e.Value = "x" }, func(e *Expression) { e.Name = "x" }, func(e *Expression) { e.Target = "x" }, func(e *Expression) { e.Operator = "x" }, func(e *Expression) { e.Intrinsic = "x" }, func(e *Expression) { e.TypeArguments = []Type{TypeI64} }, func(e *Expression) { e.Fields = []string{"x"} }} {
			e := Expression{Op: op, Type: result, Arguments: []Expression{literal, literal, position("0")}}
			edit(&e)
			if validateStringExpression(e) == nil {
				t.Fatal("metadata")
			}
		}
	}
}

func TestStringSearchPositionOwnSequencing(t *testing.T) {
	for _, op := range []string{"string-find", "string-find-last", "string-includes", "string-prefix", "string-suffix"} {
		result := TypeBool
		if op == "string-find" || op == "string-find-last" {
			result = TypeI64
		}
		e := Expression{Op: op, Type: result, Arguments: []Expression{{Op: "call", Name: "text", Type: TypeString}, {Op: "call", Name: "needle", Type: TypeString}, {Op: "call", Name: "position", Type: TypeI64}}}
		if needsCPPSequencing(e, map[string]bool{"text": true, "needle": true, "position": true}) {
			t.Fatal("duplicate owning staging")
		}
		output := emitCPPStringSearch(e, []string{"text_effect()", "needle_effect()", "position_effect()"})
		previous := -1
		for _, call := range []string{"text_effect()", "needle_effect()", "position_effect()"} {
			index := strings.Index(output, call)
			if strings.Count(output, call) != 1 || index <= previous {
				t.Fatal("operand sequencing")
			}
			previous = index
		}
	}
}
