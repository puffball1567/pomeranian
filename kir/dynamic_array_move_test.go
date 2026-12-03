package kir

import (
	"strings"
	"testing"
)

func TestDynamicArrayAssignmentMove(t *testing.T) {
	typ := DynamicArrayType(TypeI64)
	x := Expression{Op: "variable", Type: typ, Name: "xs"}
	v := Expression{Op: "constant", Type: TypeI64, Value: "7"}
	e := Expression{Op: "dynamic-append", Type: typ, Arguments: []Expression{x, v}}
	s := Statement{Op: "assign", Name: "xs", Value: &e}
	names := map[string]string{"xs": "l0"}
	got := cppDynamicAssignmentBindings(s, Function{}, names)
	if got["xs"] != "std::move(l0)" || names["xs"] != "l0" {
		t.Fatal("self-assignment move or original bindings", got, names)
	}
	index := 0
	code, err := emitCPPStatements(Function{}, []Statement{s}, names, map[string]Type{"xs": typ}, nil, &index, 1, nil, cppContractProof{})
	if err != nil || !strings.Contains(code, "auto kir_dynamic_arg0 = std::move(l0);") || !strings.Contains(code, "l0 = ") {
		t.Fatal("move lowering", err, code)
	}
	for _, test := range []struct {
		name   string
		change func(*Statement)
	}{
		{"different destination", func(s *Statement) { s.Name = "other" }},
		{"unknown call", func(s *Statement) { s.Value.Arguments[1] = Expression{Op: "call", Type: TypeI64, Target: "unknown"} }},
		{"old value observed", func(s *Statement) {
			s.Value.Arguments[1] = Expression{Op: "dynamic-len", Type: TypeI64, Arguments: []Expression{x}}
		}},
		{"old value projected", func(s *Statement) {
			s.Value.Arguments[1] = Expression{Op: "record-field", Name: "value", Type: TypeI64, Arguments: []Expression{{Op: "dynamic-read", Type: dynamicArrayResult(TypeI64), Arguments: []Expression{x, v}}}}
		}},
		{"not whole append", func(s *Statement) { s.Value.Op = "dynamic-read" }},
	} {
		t.Run(test.name, func(t *testing.T) {
			value := e
			value.Arguments = append([]Expression(nil), e.Arguments...)
			s := Statement{Op: "assign", Name: "xs", Value: &value}
			test.change(&s)
			if got := cppDynamicAssignmentBindings(s, Function{}, names); got["xs"] != "l0" {
				t.Fatal("unsafe move", got)
			}
		})
	}
	f := Function{Parameters: []Value{{Name: "xs", Type: typ, Ownership: OwnershipBorrow}}}
	if got := cppDynamicAssignmentBindings(s, f, names); got["xs"] != "l0" {
		t.Fatal("borrowed parameter moved")
	}
}
