package kir

import (
	"bytes"
	"testing"
)

func TestGenericLayoutConstraintsAndTransport(t *testing.T) {
	p, q := ParameterType("T"), ParameterType("U")
	inner := RecordType([]RecordField{{"a", p}, {"b", q}})
	record := RecordType([]RecordField{{"a", TypeU8}, {"body", inner}, {"tail", ArrayType(2, p)}})
	for _, constraint := range []string{"any", "ordered", "comparable", "integer", "signedInteger", "unsignedInteger", "number", "floating"} {
		f := Function{Name: "Layout", Symbol: "layout", Result: TypeI64, TypeParameters: []TypeParameter{{Name: "T", Constraint: constraint}, {Name: "U", Constraint: "number"}}}
		for _, typ := range []Type{p, ArrayType(3, p), record} {
			for _, op := range []string{"layout-size", "layout-align", "layout-offset"} {
				if op == "layout-offset" && typ != record {
					continue
				}
				e := Expression{Op: op, Type: TypeI64, TypeArguments: []Type{typ}}
				if op == "layout-offset" {
					e.Name = "body.b"
				}
				want := integerParameterConstraint(constraint) || numericParameterConstraint(constraint)
				if err := validateFunctionLayoutQuery(f, e); (err == nil) != want {
					t.Fatal(constraint, op, typ, err)
				}
				if validateLayoutQuery(e) == nil {
					t.Fatal("unbound symbolic layout accepted")
				}
				if !want {
					continue
				}
				f.Body = []Statement{ownedReturn(e)}
				m := testRecordModule()
				m.Functions = append(m.Functions, f)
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
					t.Fatal("unstable layout transport", err)
				}
				cpp, err := EmitCPP(decoded)
				if err != nil || op == "layout-offset" && !bytes.Contains(cpp, []byte("using kir_layout_type = ")) {
					t.Fatal("generic layout emission", err)
				}
				if _, err := EmitGo(decoded, "sample"); err == nil {
					t.Fatal("C++ layout admitted by retained Go emitter")
				}
			}
		}
	}
	f := Function{TypeParameters: []TypeParameter{{Name: "T", Constraint: "number"}}}
	for _, typ := range []Type{q, TypeString, DynamicArrayType(p), FunctionType(nil, p), RecordType([]RecordField{{"value", TypeString}})} {
		if validateFunctionLayoutQuery(f, Expression{Op: "layout-size", Type: TypeI64, TypeArguments: []Type{typ}}) == nil {
			t.Fatal("unproven representation accepted", typ)
		}
	}
}
