package kir

import (
	"bytes"
	"testing"
)

func TestGenericBitContextsAndTransport(t *testing.T) {
	p, c := ParameterType("T"), ParameterType("C")
	for _, constraint := range []string{"any", "comparable", "ordered", "number", "floating", "integer", "signedInteger", "unsignedInteger"} {
		f := Function{TypeParameters: []TypeParameter{{Name: "T", Constraint: constraint}, {Name: "C", Constraint: constraint}}}
		for _, op := range []string{"bitWidth", "bitFloor", "bitCeil", "hasSingleBit", "rotateLeft", "rotateRight", "reverseBits", "reverseBytes"} {
			result, code := p, "bit-transform"
			args := []Expression{ownedVar("a", p)}
			switch op {
			case "bitWidth":
				result, code = TypeI64, "bit-shape"
			case "hasSingleBit":
				result, code = TypeBool, "bit-shape"
			case "bitFloor", "bitCeil":
				code = "bit-shape"
			case "rotateLeft", "rotateRight":
				args = append(args, ownedVar("count", c))
			}
			e := Expression{Op: code, Operator: op, Type: result, Arguments: args}
			validate := func(e Expression) error {
				if code == "bit-shape" {
					return validateFunctionBitShape(f, e)
				}
				return validateFunctionBitTransform(f, e)
			}
			if err := validate(e); (err == nil) != (constraint == "unsignedInteger") {
				t.Fatal(op, constraint, err)
			}
			if code == "bit-shape" && validateBitShape(e) == nil || code == "bit-transform" && validateBitTransform(e) == nil {
				t.Fatal("context-free parameter admitted", op)
			}
			for _, bad := range []Expression{func() Expression { b := e; b.Fields = []string{"unexpected"}; return b }(), func() Expression { b := e; b.TypeArguments = []Type{p}; return b }(), func() Expression { b := e; b.Type = TypeVoid; return b }(), func() Expression { b := e; b.Arguments = nil; return b }()} {
				if validate(bad) == nil {
					t.Fatal("malformed bit expression accepted", op)
				}
			}
		}
	}
	for _, constraint := range []string{"any", "number", "floating", "integer", "signedInteger", "unsignedInteger"} {
		f := Function{TypeParameters: []TypeParameter{{Name: "T", Constraint: "unsignedInteger"}, {Name: "C", Constraint: constraint}}}
		e := Expression{Op: "bit-transform", Operator: "rotateLeft", Type: p, Arguments: []Expression{ownedVar("a", p), ownedVar("c", c)}}
		if err := validateFunctionBitTransform(f, e); (err == nil) != integerParameterConstraint(constraint) {
			t.Fatal("count constraint", constraint, err)
		}
	}
	for _, op := range []string{"bitWidth", "bitFloor", "bitCeil", "hasSingleBit", "rotateLeft", "rotateRight", "reverseBits", "reverseBytes"} {
		result, concrete, code := p, TypeU8, "bit-transform"
		args := []Expression{ownedVar("a", p)}
		params := []Value{{Name: "a", Type: p}}
		types := []TypeParameter{{Name: "T", Constraint: "unsignedInteger"}}
		actuals := []Expression{{Op: "constant", Type: TypeU8, Value: "127"}}
		typeArgs := []Type{TypeU8}
		switch op {
		case "bitWidth":
			result, concrete, code = TypeI64, TypeI64, "bit-shape"
		case "hasSingleBit":
			result, concrete, code = TypeBool, TypeBool, "bit-shape"
		case "bitFloor", "bitCeil":
			code = "bit-shape"
		case "rotateLeft", "rotateRight":
			args = append(args, ownedVar("c", c))
			params = append(params, Value{Name: "c", Type: c})
			types = append(types, TypeParameter{Name: "C", Constraint: "integer"})
			actuals = append(actuals, Expression{Op: "constant", Type: TypeI64, Value: "-9223372036854775808"})
			typeArgs = append(typeArgs, TypeI64)
		}
		e := Expression{Op: code, Operator: op, Type: result, Arguments: args}
		f := Function{Name: "F", Symbol: "generic_bits", TypeParameters: types, Parameters: params, Result: result, Body: []Statement{ownedReturn(e)}}
		call := ownedCall(f.Symbol, concrete, actuals...)
		call.TypeArguments = typeArgs
		m := testRecordModule()
		m.Entry = "entry"
		m.Functions = []Function{f, {Name: "Entry", Symbol: "entry", Result: concrete, ExportC: true, Body: []Statement{ownedReturn(call)}}}
		data, _, err := Encode(m)
		if err != nil {
			t.Fatal(op, err)
		}
		decoded, err := Decode(data)
		if err != nil {
			t.Fatal(op, err)
		}
		again, _, err := Encode(decoded)
		if err != nil || !bytes.Equal(data, again) {
			t.Fatal("unstable transport", op, err)
		}
		cpp, err := EmitCPP(decoded)
		if err != nil || bytes.Contains(cpp, []byte("__FAST_MATH__")) {
			t.Fatal("bit emission or floating profile", op, err)
		}
		if _, err := EmitGo(decoded, "sample"); err == nil {
			t.Fatal("unsupported Go bit operation admitted", op)
		}
	}
}
