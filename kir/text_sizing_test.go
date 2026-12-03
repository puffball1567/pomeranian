package kir

import "testing"

func TestTextSizingKIR(t *testing.T) {
	text := ownedVar("input", TypeString)
	size := ownedVar("size", TypeI64)
	budget := ownedVar("budget", TypeI64)
	for _, op := range []string{"string-repeat-bytes", "string-pad-start-bytes", "string-pad-end-bytes"} {
		args := []Expression{text, size}
		if op != "string-repeat-bytes" {
			args = append(args, ownedVar("pattern", TypeString))
		}
		args = append(args, budget)
		e := Expression{Op: op, Type: checkedByteStringResultType(), Arguments: args}
		if err := validateTextSizing(e); err != nil {
			t.Fatal(op, err)
		}
		for _, change := range []func(*Expression){
			func(e *Expression) { e.Arguments = e.Arguments[:1] },
			func(e *Expression) { e.Arguments[0].Type = TypeU8 },
			func(e *Expression) { e.Arguments[1].Type = TypeU64 },
			func(e *Expression) { e.Arguments[len(e.Arguments)-1].Type = TypeBool },
			func(e *Expression) { e.Type = TypeString },
			func(e *Expression) { e.TypeArguments = []Type{TypeI64} },
		} {
			invalid := e
			invalid.Arguments = append([]Expression(nil), e.Arguments...)
			change(&invalid)
			if err := validateTextSizing(invalid); err == nil {
				t.Fatalf("invalid byte sizing accepted: %+v", invalid)
			}
		}
	}
}
