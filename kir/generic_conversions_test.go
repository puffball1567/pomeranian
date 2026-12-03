package kir

import (
	"bytes"
	"testing"
)

func TestGenericConversionContextsAndTransport(t *testing.T) {
	p, q := ParameterType("I"), ParameterType("F")
	constraints := []string{"any", "comparable", "ordered", "integer", "signedInteger", "unsignedInteger", "number", "floating"}
	for _, constraint := range constraints {
		f := Function{Name: "Discard", Symbol: "discard", TypeParameters: []TypeParameter{{Name: "I", Constraint: constraint}}, Parameters: []Value{{Name: "a", Type: p}}, Result: TypeVoid, Body: []Statement{voidDiscard(ownedVar("a", p))}}
		m := testRecordModule()
		m.Functions = append(m.Functions, f)
		want := constraint != "any"
		if err := Validate(m); (err == nil) != want {
			t.Fatal("discard constraint", constraint, err)
		}
	}
	for _, to := range constraints {
		for _, from := range constraints {
			f := Function{TypeParameters: []TypeParameter{{Name: "I", Constraint: to}, {Name: "F", Constraint: from}}}
			checked := Expression{Op: "float-to-integer", Type: RecordType([]RecordField{{"ok", TypeBool}, {"value", p}}), Arguments: []Expression{ownedVar("a", q)}}
			if err := validateFunctionFloatingInteger(f, checked); (err == nil) != (integerParameterConstraint(to) && from == "floating") {
				t.Fatal("checked constraints", to, from, err)
			}
			if validateFloatingInteger(checked) == nil {
				t.Fatal("context-free checked conversion admitted parameters")
			}
			cast := Expression{Op: "convert", Target: string(p), Type: p, Arguments: []Expression{ownedVar("a", q)}}
			want := integerParameterConstraint(to) && integerParameterConstraint(from) || to == "floating" && (integerParameterConstraint(from) || numericParameterConstraint(from)) || to == "number" && integerParameterConstraint(from)
			if err := validateFunctionNumericConversion(f, cast); (err == nil) != want {
				t.Fatal("integer constraints", to, from, err)
			}
			for _, target := range []Type{TypeI8, TypeU64, TypeF32, TypeF64} {
				cast.Type, cast.Target = target, string(target)
				want := integerParameterConstraint(from) || isFloating(target) && numericParameterConstraint(from)
				if err := validateFunctionNumericConversion(f, cast); (err == nil) != want {
					t.Fatal("concrete target", target, from, err)
				}
			}
		}
	}
	f := Function{Name: "Convert", Symbol: "convert", TypeParameters: []TypeParameter{{Name: "I", Constraint: "integer"}, {Name: "F", Constraint: "floating"}}, Parameters: []Value{{Name: "a", Type: q}}, Result: p}
	checked := Expression{Op: "float-to-integer", Type: RecordType([]RecordField{{"ok", TypeBool}, {"value", p}}), Arguments: []Expression{ownedVar("a", q)}}
	f.Body = []Statement{ownedReturn(Expression{Op: "record-field", Name: "value", Type: p, Arguments: []Expression{checked}})}
	call := ownedCall(f.Symbol, TypeI64, Expression{Op: "constant", Type: TypeF64, Value: "42.75"})
	call.TypeArguments = []Type{TypeI64, TypeF64}
	m := Module{Version: Version, Name: "generic_conversions", Memory: MemoryHosted, Entry: "entry", Functions: []Function{f, {Name: "Entry", Symbol: "entry", ExportC: true, Result: TypeI64, Body: []Statement{ownedReturn(call)}}}}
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
		t.Fatal("unstable generic conversion transport", err)
	}
	cpp, err := EmitCPP(decoded)
	if err != nil || !bytes.Contains(cpp, []byte("kir_try_integer<")) || !bytes.Contains(cpp, []byte("__FAST_MATH__")) {
		t.Fatal("missing conversion or IEEE profile", err)
	}
	if _, err := EmitGo(decoded, "sample"); err == nil {
		t.Fatal("unsupported checked conversion admitted by Go backend")
	}
	castValue := Expression{Op: "convert", Type: p, Target: string(p), Arguments: []Expression{ownedVar("a", q)}}
	integer := Function{Name: "Cast", Symbol: "cast", TypeParameters: []TypeParameter{{Name: "I", Constraint: "integer"}, {Name: "F", Constraint: "integer"}}, Parameters: []Value{{Name: "a", Type: q}}, Result: p, Body: []Statement{voidDiscard(castValue), ownedReturn(castValue)}}
	call = ownedCall(integer.Symbol, TypeI64, Expression{Op: "constant", Type: TypeU8, Value: "42"})
	call.TypeArguments = []Type{TypeI64, TypeU8}
	m.Functions = []Function{integer, {Name: "Entry", Symbol: "entry", Result: TypeI64, ExportC: true, Body: []Statement{ownedReturn(call)}}}
	cpp, err = EmitCPP(m)
	if err != nil || bytes.Contains(cpp, []byte("__FAST_MATH__")) {
		t.Fatal("integer conversion acquired a floating profile", err)
	}
	if _, err := EmitGo(m, "sample"); err != nil {
		t.Fatal("retained integer conversion emission", err)
	}
	cast := Expression{Op: "convert", Type: p, Target: string(p), Arguments: []Expression{ownedVar("a", q)}}
	for _, mutate := range []func(*Expression){
		func(e *Expression) { e.Arguments = nil },
		func(e *Expression) { e.Fields = []string{"unexpected"} },
		func(e *Expression) { e.TypeArguments = []Type{p} },
		func(e *Expression) { e.Target = "i64" },
		func(e *Expression) { e.Intrinsic = "cast" },
	} {
		bad := cast
		mutate(&bad)
		if validateFunctionNumericConversion(integer, bad) == nil {
			t.Fatal("malformed numeric conversion admitted")
		}
	}
	for _, mutate := range []func(*Expression){
		func(e *Expression) { e.Arguments = nil }, func(e *Expression) { e.Fields = []string{"unexpected"} }, func(e *Expression) { e.TypeArguments = []Type{p} }, func(e *Expression) { e.Type = TypeI64 },
	} {
		bad := checked
		mutate(&bad)
		if validateFunctionFloatingInteger(f, bad) == nil {
			t.Fatal("malformed checked conversion admitted")
		}
	}
}
