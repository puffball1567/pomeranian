package kir

import (
	"bytes"
	"testing"
)

func TestGenericIntegerTextContextsAndTransport(t *testing.T) {
	p, b := ParameterType("I"), ParameterType("B")
	constraints := []string{"any", "comparable", "ordered", "number", "floating", "integer", "signedInteger", "unsignedInteger"}
	for _, valueConstraint := range constraints {
		for _, baseConstraint := range constraints {
			f := Function{TypeParameters: []TypeParameter{{Name: "I", Constraint: valueConstraint}, {Name: "B", Constraint: baseConstraint}}}
			format := Expression{Op: "string-from-integer", Type: TypeString, Arguments: []Expression{ownedVar("a", p), ownedVar("base", b)}}
			parse := Expression{Op: "string-parse-integer", Type: RecordType([]RecordField{{"ok", TypeBool}, {"value", p}}), Arguments: []Expression{ownedVar("text", TypeString), ownedVar("base", b)}}
			for _, e := range []Expression{format, parse} {
				want := integerParameterConstraint(valueConstraint) && integerParameterConstraint(baseConstraint)
				if err := validateFunctionStringInteger(f, e); (err == nil) != want {
					t.Fatal("constraints", e.Op, valueConstraint, baseConstraint, err)
				}
				if validateStringInteger(e) == nil {
					t.Fatal("context-free parameter admitted", e.Op)
				}
				unary := e
				unary.Arguments = e.Arguments[:1]
				if err := validateFunctionStringInteger(f, unary); (err == nil) != integerParameterConstraint(valueConstraint) {
					t.Fatal("default radix", e.Op, valueConstraint, err)
				}
			}
		}
	}
	format := Expression{Op: "string-from-integer", Type: TypeString, Arguments: []Expression{ownedVar("a", p), ownedVar("base", b)}}
	f := Function{Name: "Format", Symbol: "format", TypeParameters: []TypeParameter{{Name: "I", Constraint: "integer"}, {Name: "B", Constraint: "integer"}}, Parameters: []Value{{Name: "a", Type: p}, {Name: "base", Type: b}}, Result: TypeString, Body: []Statement{ownedReturn(format)}}
	parse := Expression{Op: "string-parse-integer", Type: RecordType([]RecordField{{"ok", TypeBool}, {"value", p}}), Arguments: []Expression{ownedVar("text", TypeString), ownedVar("base", b)}}
	g := Function{Name: "Parse", Symbol: "parse", TypeParameters: f.TypeParameters, Parameters: []Value{{Name: "text", Type: TypeString}, {Name: "base", Type: b}}, Result: p, Body: []Statement{ownedReturn(Expression{Op: "record-field", Name: "value", Type: p, Arguments: []Expression{parse}})}}
	call := ownedCall(f.Symbol, TypeString, Expression{Op: "constant", Type: TypeI64, Value: "42"}, Expression{Op: "constant", Type: TypeU8, Value: "16"})
	call.TypeArguments = []Type{TypeI64, TypeU8}
	read := ownedCall(g.Symbol, TypeI64, call, Expression{Op: "constant", Type: TypeU8, Value: "16"})
	read.TypeArguments = call.TypeArguments
	m := Module{Version: Version, Name: "generic_integer_text", Memory: MemoryHosted, Entry: "entry", Functions: []Function{f, g, {Name: "Entry", Symbol: "entry", ExportC: true, Result: TypeI64, Body: []Statement{ownedReturn(read)}}}}
	data, _, err := Encode(m)
	if err != nil {
		t.Fatal(err)
	}
	decoded, err := Decode(data)
	if err != nil {
		t.Fatal(err)
	}
	again, _, err := Encode(decoded)
	if err != nil || !bytes.Equal(data, again) {
		t.Fatal("unstable generic integer text transport", err)
	}
	cpp, err := EmitCPP(decoded)
	if err != nil || bytes.Contains(cpp, []byte("__FAST_MATH__")) {
		t.Fatal("integer text emission/profile", err)
	}
	if _, err := EmitGo(decoded, "sample"); err == nil {
		t.Fatal("unsupported text operations exposed by Go emitter")
	}
	for _, e := range []Expression{format, parse} {
		for _, mutate := range []func(*Expression){func(e *Expression) { e.Arguments = nil }, func(e *Expression) { e.Type = TypeBool }, func(e *Expression) { e.Fields = []string{"unexpected"} }, func(e *Expression) { e.TypeArguments = []Type{p} }, func(e *Expression) { e.Op = "unknown" }} {
			bad := e
			mutate(&bad)
			if validateFunctionStringInteger(f, bad) == nil {
				t.Fatal("invalid text metadata/shape admitted", e.Op)
			}
		}
	}
	// Each operator stages both operands itself, so its symbolic effect trees do
	// not need the generic sibling staging wrapper or an ownership exemption.
	for _, e := range []Expression{format, parse} {
		effect := e
		effect.Arguments = append([]Expression(nil), e.Arguments...)
		effect.Arguments[1] = ownedCall("base", b, ownedVar("base", b))
		effect.Arguments[1].TypeArguments = []Type{b}
		if needsCPPSequencing(effect, map[string]bool{"base": true}) {
			t.Fatal("redundant generic staging", e.Op)
		}
		f.Body = []Statement{voidDiscard(effect)}
		if err := validateFunctionForeignSequencing(f, map[string]bool{"base": true}, nil); err != nil {
			t.Fatal(err)
		}
	}
}
