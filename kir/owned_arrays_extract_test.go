package kir

import "testing"

func ownedArrayExtractionModule(op string) Module {
	m := ownedArrayModule()
	f := &m.Functions[3]
	xs := ownedVar("xs", f.Parameters[0].Type)
	e := Expression{Op: op, Type: dynamicArrayResult(TypeI64), Arguments: []Expression{xs}}
	if op == "dynamic-box-remove" {
		e.Arguments = append(e.Arguments, Expression{Op: "constant", Type: TypeU64, Value: "18446744073709551615"})
	}
	f.Result = e.Type
	f.Body = []Statement{ownedReturn(e)}
	return m
}

func TestOwnedArrayExtractionContracts(t *testing.T) {
	for _, op := range []string{"dynamic-box-pop", "dynamic-box-shift", "dynamic-box-remove"} {
		t.Run(op, func(t *testing.T) {
			m := ownedArrayExtractionModule(op)
			data, _, err := Encode(m)
			if err != nil {
				t.Fatal(err)
			}
			decoded, err := Decode(data)
			if err != nil {
				t.Fatal(err)
			}
			if _, err := EmitCPP(decoded); err != nil {
				t.Fatal(err)
			}
			f := InferOwnership(m).Functions[3]
			if f.Parameters[0].Ownership != OwnershipBorrowMut {
				t.Fatal("extraction must mutably borrow, not consume", f.Parameters[0])
			}
			functions := map[string]Function{f.Symbol: f}
			e := *f.Body[0].Value
			if cppReadOnlyOperand(e) || !expressionMutatesOwner(e, "xs", functions) || !foreignStatefulFunctions(functions)[f.Symbol] {
				t.Fatal("extraction mutation omitted from effects")
			}
			f.Parameters[0].Ownership = OwnershipBorrow
			m.Functions[3] = f
			if err := Validate(m); err == nil {
				t.Fatal("read-only borrow allowed destructive extraction")
			}
		})
	}
}

func TestOwnedArrayExtractionShapes(t *testing.T) {
	for _, op := range []string{"dynamic-box-pop", "dynamic-box-shift", "dynamic-box-remove"} {
		m := ownedArrayExtractionModule(op)
		e := *m.Functions[3].Body[0].Value
		for _, edit := range []func(*Expression){
			func(e *Expression) { e.Type = TypeI64 },
			func(e *Expression) { e.Type = dynamicArrayResult(OwnedScalarType(TypeI64)) },
			func(e *Expression) { e.Arguments = nil },
			func(e *Expression) {
				e.Arguments = append(e.Arguments, Expression{Op: "constant", Type: TypeBool, Value: "true"})
			},
			func(e *Expression) { e.Target = "unrelated" },
		} {
			bad := e
			bad.Arguments = append([]Expression(nil), e.Arguments...)
			edit(&bad)
			if err := validateOwnedArrayAccess(bad); err == nil {
				t.Fatal("malformed extraction accepted", bad)
			}
		}
	}
}
