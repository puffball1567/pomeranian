package kir

import (
	"bytes"
	"strings"
	"testing"
)

func TestFloatingNeighborContracts(t *testing.T) {
	for _, typ := range []Type{TypeF32, TypeF64} {
		for _, op := range []string{"copy-sign", "next-after", "next-up", "next-down"} {
			v := Expression{Op: "variable", Name: "a", Type: typ}
			e := Expression{Op: "float-neighbor", Operator: op, Type: typ, Arguments: []Expression{v}}
			if floatingNeighborArity(op) == 2 {
				e.Arguments = append(e.Arguments, v)
			}
			f := Function{Name: "Neighbor", Symbol: "neighbor", Parameters: []Value{{Name: "a", Type: typ}}, Result: typ, Body: []Statement{ownedReturn(e)}}
			m := testRecordModule()
			m.Functions = append(m.Functions, f)
			encoded, _, err := Encode(m)
			if err != nil {
				t.Fatal(op, typ, err)
			}
			decoded, err := Decode(encoded)
			if err != nil {
				t.Fatal(err)
			}
			again, _, err := Encode(decoded)
			if err != nil || !bytes.Equal(encoded, again) {
				t.Fatal("unstable neighbor transport", err)
			}
			code, err := EmitCPP(decoded)
			if err != nil || !bytes.Contains(code, []byte("kir_neighbor_value")) {
				t.Fatal("missing neighbor emission", err)
			}
			if _, err := EmitGo(decoded, "sample"); err == nil {
				t.Fatal("retained backend admitted floating neighbors")
			}
		}
	}
	typ := ParameterType("T")
	e := Expression{Op: "float-neighbor", Operator: "next-after", Type: typ, Arguments: []Expression{ownedVar("a", typ), ownedVar("b", typ)}}
	for _, constraint := range []string{"floating", "number", "ordered", "comparable", "integer", "any"} {
		f := Function{TypeParameters: []TypeParameter{{Name: "T", Constraint: constraint}}}
		if (validateFloatingNeighbor(f, e) == nil) != (constraint == "floating") {
			t.Fatal("constraint", constraint)
		}
	}
	valid := Expression{Op: "float-neighbor", Operator: "next-after", Type: TypeF32, Arguments: []Expression{ownedVar("a", TypeF32), ownedVar("b", TypeF32)}}
	for name, change := range map[string]func(*Expression){
		"unknown":     func(e *Expression) { e.Operator = "next" },
		"missing":     func(e *Expression) { e.Arguments = nil },
		"extra":       func(e *Expression) { e.Arguments = append(e.Arguments, e.Arguments[0]) },
		"unary arity": func(e *Expression) { e.Operator = "next-up" },
		"result":      func(e *Expression) { e.Type = TypeF64 },
		"operand":     func(e *Expression) { e.Arguments[1].Type = TypeF64 },
		"integers":    func(e *Expression) { e.Type = TypeU32; e.Arguments[0].Type = TypeU32; e.Arguments[1].Type = TypeU32 },
		"name":        func(e *Expression) { e.Name = "x" },
		"target":      func(e *Expression) { e.Target = "x" },
		"value":       func(e *Expression) { e.Value = "x" },
		"intrinsic":   func(e *Expression) { e.Intrinsic = "x" },
		"fields":      func(e *Expression) { e.Fields = []string{"x"} },
		"types":       func(e *Expression) { e.TypeArguments = []Type{TypeF32} },
	} {
		t.Run(name, func(t *testing.T) {
			bad := valid
			bad.Arguments = append([]Expression(nil), valid.Arguments...)
			change(&bad)
			if validateFloatingNeighbor(Function{}, bad) == nil {
				t.Fatal("malformed neighbor admitted")
			}
		})
	}
}

func TestFloatingNeighborStaging(t *testing.T) {
	e := Expression{Op: "float-neighbor", Operator: "next-after", Type: TypeF32, Arguments: []Expression{{Op: "call", Type: TypeF32, Target: "first"}, {Op: "call", Type: TypeF32, Target: "second"}}}
	code := emitCPPFloatingNeighbor(e, []string{"First()", "Second()"})
	if strings.Count(code, "First()") != 1 || strings.Count(code, "Second()") != 1 || strings.Index(code, "First()") > strings.Index(code, "Second()") || !strings.Contains(code, "const float kir_neighbor_value = First();") || !strings.Contains(code, "const float kir_neighbor_direction = Second();") || strings.Contains(code, "noexcept") || needsCPPSequencing(e, map[string]bool{"first": true, "second": true}) {
		t.Fatal(code)
	}
	if cppReadOnlyOperand(e) {
		t.Fatal("floating environment effects classified as pure")
	}
}
