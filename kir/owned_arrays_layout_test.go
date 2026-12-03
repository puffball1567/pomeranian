package kir

import "testing"

func ownedArrayLayoutModule(op string) Module {
	m := ownedArrayModule()
	f := &m.Functions[3]
	e := Expression{Op: op, Type: TypeBool, Arguments: []Expression{ownedVar("xs", f.Parameters[0].Type)}}
	if op == "dynamic-box-clear" {
		e.Type = TypeI64
	} else {
		e.Arguments = append(e.Arguments, Expression{Op: "constant", Type: TypeI64, Value: "-9223372036854775808"})
		if op != "dynamic-box-truncate" {
			e.Arguments = append(e.Arguments, Expression{Op: "constant", Type: TypeU64, Value: "18446744073709551615"})
		}
	}
	f.Result, f.Body = e.Type, []Statement{ownedReturn(e)}
	return m
}

func TestOwnedArrayLayoutContracts(t *testing.T) {
	for _, op := range []string{"dynamic-box-swap", "dynamic-box-move", "dynamic-box-clear", "dynamic-box-truncate"} {
		t.Run(op, func(t *testing.T) {
			m := ownedArrayLayoutModule(op)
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
				t.Fatal("layout operation did not infer mutable borrowing", f.Parameters[0])
			}
			e := *f.Body[0].Value
			functions := map[string]Function{f.Symbol: f}
			if cppReadOnlyOperand(e) || !expressionMutatesOwner(e, "xs", functions) || !foreignStatefulFunctions(functions)[f.Symbol] {
				t.Fatal("layout mutation omitted from effects")
			}
			f.Parameters[0].Ownership = OwnershipBorrow
			m.Functions[3] = f
			if err := Validate(m); err == nil {
				t.Fatal("read-only borrow allowed layout mutation")
			}
		})
	}
}

func TestOwnedArrayLayoutValidation(t *testing.T) {
	for _, op := range []string{"dynamic-box-swap", "dynamic-box-move", "dynamic-box-clear", "dynamic-box-truncate"} {
		e := *ownedArrayLayoutModule(op).Functions[3].Body[0].Value
		for _, edit := range []func(*Expression){
			func(e *Expression) { e.Type = TypeVoid },
			func(e *Expression) { e.Target = "unrelated" },
			func(e *Expression) { e.Arguments = nil },
			func(e *Expression) {
				e.Arguments = append(e.Arguments, Expression{Op: "constant", Type: TypeBool, Value: "true"})
			},
			func(e *Expression) { e.Arguments[0].Type = DynamicArrayType(TypeI64) },
		} {
			bad := e
			bad.Arguments = append([]Expression(nil), e.Arguments...)
			edit(&bad)
			if err := validateOwnedArrayAccess(bad); err == nil {
				t.Fatal("malformed layout operation accepted", bad)
			}
		}
	}
}
