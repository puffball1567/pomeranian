package kir

import (
	"bytes"
	"testing"
)

func TestGenericStepLoweringAndTransport(t *testing.T) {
	p := ParameterType("T")
	for _, constraint := range []string{"any", "ordered", "comparable", "integer", "signedInteger", "unsignedInteger", "number", "floating"} {
		f := Function{Name: "Step", Symbol: "step", TypeParameters: []TypeParameter{{Name: "T", Constraint: constraint}}, Parameters: []Value{{Name: "a", Type: p}}, Result: ArrayType(2, p)}
		unit := Expression{Op: "convert", Type: p, Target: string(p), Arguments: []Expression{{Op: "constant", Type: TypeI64, Value: "1"}}}
		array := ArrayType(1, p)
		index := Expression{Op: "constant", Type: TypeI64, Value: "0"}
		update := Statement{Op: "assign", Name: "x", Type: p, Value: ptrExpression(Expression{Op: "binary", Operator: "+", Type: p, Arguments: []Expression{ownedVar("x", p), unit}})}
		f.Body = []Statement{ownedDeclare("x", ownedVar("a", p)), ownedDeclare("xs", Expression{Op: "array-new", Type: array, Arguments: []Expression{ownedVar("a", p)}}), update, {Op: "array-update", Name: "xs", Type: array, Operator: "-", Index: &index, Value: &unit}, {Op: "while", Condition: ptrExpression(effectBool(false)), Body: []Statement{update}}, ownedReturn(Expression{Op: "array-new", Type: f.Result, Arguments: []Expression{ownedVar("x", p), {Op: "array-index", Type: p, Arguments: []Expression{ownedVar("xs", array), index}}}})}
		typ, value := TypeI64, "41"
		if constraint == "floating" {
			typ, value = TypeF64, "41.0"
		}
		if constraint == "unsignedInteger" {
			typ = TypeU64
		}
		call := ownedCall(f.Symbol, ArrayType(2, typ), Expression{Op: "constant", Type: typ, Value: value})
		call.TypeArguments = []Type{typ}
		read := Expression{Op: "array-index", Type: typ, Arguments: []Expression{call, index}}
		m := Module{Version: Version, Name: "generic_steps", Memory: MemoryHosted, Entry: "entry", Functions: []Function{f, {Name: "Entry", Symbol: "entry", ExportC: true, Result: typ, Body: []Statement{ownedReturn(read)}}}}
		want := integerParameterConstraint(constraint) || numericParameterConstraint(constraint)
		data, _, err := Encode(m)
		if (err == nil) != want {
			t.Fatal(constraint, err)
		}
		if !want {
			continue
		}
		decoded, err := Decode(data)
		if err != nil {
			t.Fatal(err)
		}
		again, _, err := Encode(decoded)
		if err != nil || !bytes.Equal(data, again) {
			t.Fatal("unstable step transport", err)
		}
		cpp, err := EmitCPP(decoded)
		if err != nil || bytes.Contains(data, []byte("update-unit")) || bytes.Contains(cpp, []byte("update-unit")) {
			t.Fatal("private frontend unit escaped", err)
		}
	}
}
