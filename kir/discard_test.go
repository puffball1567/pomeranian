package kir

import (
	"strings"
	"testing"
)

func TestScalarDiscardValidation(t *testing.T) {
	one := Expression{Op: "constant", Type: TypeU32, Value: "1"}
	ret := ownedReturn(one)
	for _, tc := range []struct {
		name    string
		discard Statement
		want    string
	}{
		{"scalar", Statement{Op: "discard", Value: &one}, ""},
		{"missing", Statement{Op: "discard"}, "invalid discard"},
		{"name", Statement{Op: "discard", Name: "x", Value: &one}, "invalid discard"},
		{"type", Statement{Op: "discard", Type: TypeU32, Value: &one}, "invalid discard"},
		{"condition", Statement{Op: "discard", Condition: &one, Value: &one}, "invalid discard"},
		{"then", Statement{Op: "discard", Then: []Statement{ret}, Value: &one}, "invalid discard"},
		{"else", Statement{Op: "discard", Else: []Statement{ret}, Value: &one}, "invalid discard"},
		{"body", Statement{Op: "discard", Body: []Statement{ret}, Value: &one}, "non-block"},
		{"fresh owner", Statement{Op: "discard", Value: ptrExpression(ownedNew(one))}, ""},
		{"unknown variable", Statement{Op: "discard", Value: ptrExpression(ownedVar("missing", TypeU32))}, "missing"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			m := Module{Version: Version, Name: "discard", Memory: MemoryHosted, Entry: "entry", Functions: []Function{{Name: "Result", Symbol: "entry", ExportC: true, Result: TypeU32, Body: []Statement{tc.discard, ret}}}}
			err := Validate(m)
			if tc.want != "" {
				if err == nil || !strings.Contains(err.Error(), tc.want) {
					t.Fatalf("got %v, want %s", err, tc.want)
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			goCode, err := EmitGo(m, "main")
			if err != nil || !strings.Contains(string(goCode), "_ = ") {
				t.Fatalf("Go discard missing: %v", err)
			}
			cppCode, err := EmitCPP(m)
			if err != nil || !strings.Contains(string(cppCode), "(void)(") {
				t.Fatalf("C++ discard missing: %v", err)
			}
		})
	}
}

func TestDiscardChecksOwnerEffectsInsideScalarExpression(t *testing.T) {
	one := Expression{Op: "constant", Type: TypeU32, Value: "1"}
	x := ownedVar("x", OwnedScalarType(TypeU32))
	m := Module{Version: Version, Name: "discard-effects", Memory: MemoryHosted, Entry: "entry", Functions: []Function{
		{Name: "Take", Symbol: "take", Result: TypeU32, Parameters: []Value{{Name: "x", Type: x.Type}}, Body: []Statement{ownedDeclare("y", x), ownedReturn(ownedRead(ownedVar("y", x.Type)))}},
		{Name: "Result", Symbol: "entry", ExportC: true, Result: TypeU32, Body: []Statement{ownedDeclare("x", ownedNew(one)), {Op: "discard", Value: ptrExpression(Expression{Op: "call", Type: TypeU32, Target: "take", Arguments: []Expression{x}})}, ownedReturn(ownedRead(x))}},
	}}
	if err := Validate(m); err == nil || !strings.Contains(err.Error(), "used after consume") {
		t.Fatalf("discard ignored consume effect: %v", err)
	}
}
