package kir

import (
	"bytes"
	"testing"
)

func TestSymbolicNumericTargetContextsAndTransport(t *testing.T) {
	p, q := ParameterType("To"), ParameterType("From")
	constraints := []string{"any", "comparable", "ordered", "integer", "signedInteger", "unsignedInteger", "number", "floating"}
	for _, to := range constraints {
		for _, from := range constraints {
			f := Function{TypeParameters: []TypeParameter{{Name: "To", Constraint: to}, {Name: "From", Constraint: from}}}
			e := Expression{Op: "convert", Type: p, Target: string(p), Arguments: []Expression{ownedVar("a", q)}}
			numericSource := integerParameterConstraint(from) || numericParameterConstraint(from)
			want := integerParameterConstraint(to) && integerParameterConstraint(from) || to == "floating" && numericSource || to == "number" && integerParameterConstraint(from)
			if err := validateFunctionNumericConversion(f, e); (err == nil) != want {
				t.Fatal("independent constraints", to, from, err)
			}
			e.Arguments = []Expression{ownedVar("a", p)}
			same := integerParameterConstraint(to) || numericParameterConstraint(to)
			if err := validateFunctionNumericConversion(f, e); (err == nil) != same {
				t.Fatal("identity constraint", to, err)
			}
			e.Arguments = []Expression{{Op: "constant", Type: TypeI64, Value: "1"}}
			if err := validateFunctionNumericConversion(f, e); (err == nil) != same {
				t.Fatal("typed unit", to, err)
			}
		}
	}
	for _, c := range []struct {
		to, from       string
		target, source Type
	}{
		{"floating", "number", TypeF32, TypeF64}, {"floating", "integer", TypeF64, TypeU64}, {"number", "integer", TypeF32, TypeI64}, {"number", "unsignedInteger", TypeI8, TypeU64}, {"integer", "signedInteger", TypeU8, TypeI64},
	} {
		e := Expression{Op: "convert", Type: p, Target: string(p), Arguments: []Expression{ownedVar("a", q)}}
		f := Function{Name: "Cast", Symbol: "cast", TypeParameters: []TypeParameter{{Name: "To", Constraint: c.to}, {Name: "From", Constraint: c.from}}, Parameters: []Value{{Name: "a", Type: q}}, Result: p, Body: []Statement{voidDiscard(e), ownedReturn(e)}}
		call := ownedCall(f.Symbol, c.target, Expression{Op: "constant", Type: c.source, Value: "42"})
		call.TypeArguments = []Type{c.target, c.source}
		m := Module{Version: Version, Name: "numeric_targets", Memory: MemoryHosted, Entry: "entry", Functions: []Function{f, {Name: "Entry", Symbol: "entry", ExportC: true, Result: c.target, Body: []Statement{ownedReturn(call)}}}}
		data, _, err := Encode(m)
		if err != nil {
			t.Fatal(c, err)
		}
		decoded, err := Decode(data)
		if err != nil {
			t.Fatal(err)
		}
		again, _, err := Encode(decoded)
		if err != nil || !bytes.Equal(data, again) {
			t.Fatal("unstable target transport", err)
		}
		cpp, err := EmitCPP(decoded)
		if err != nil || !bytes.Contains(cpp, []byte("kir_numeric_cast<")) {
			t.Fatal("missing native target dispatch", err)
		}
		fp := c.to == "number" || c.to == "floating" || c.from == "number" || c.from == "floating"
		if bytes.Contains(cpp, []byte("__FAST_MATH__")) != fp {
			t.Fatal("incorrect latent floating profile", c)
		}
		_, goErr := EmitGo(decoded, "sample")
		actualFloating := isFloating(c.target) || isFloating(c.source)
		if (goErr != nil) != actualFloating {
			t.Fatal("retained Go target policy", c, goErr)
		}
	}
}
