package kir

import "testing"

func ownedArrayInsertModule(op string) Module {
	m := ownedArrayModule()
	f := &m.Functions[3]
	array := f.Parameters[0].Type
	f.Parameters = []Value{{Name: "a", Type: array}}
	e := Expression{Op: op, Type: TypeBool, Arguments: []Expression{ownedVar("a", array)}}
	if op == "dynamic-box-insert" {
		f.Parameters = append(f.Parameters, Value{Name: "i", Type: TypeU64})
		e.Arguments = append(e.Arguments, ownedVar("i", TypeU64))
	}
	owner := OwnedScalarType(TypeI64)
	f.Parameters = append(f.Parameters, Value{Name: "incoming", Type: owner})
	e.Arguments = append(e.Arguments, ownedVar("incoming", owner))
	f.Result, f.Body = TypeBool, []Statement{ownedReturn(e)}
	return m
}

func TestOwnedArrayInsertContracts(t *testing.T) {
	for _, op := range []string{"dynamic-box-push", "dynamic-box-insert"} {
		t.Run(op, func(t *testing.T) {
			m := ownedArrayInsertModule(op)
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
			last := len(f.Parameters) - 1
			if f.Parameters[0].Ownership != OwnershipBorrowMut || f.Parameters[last].Ownership != OwnershipConsume {
				t.Fatal("insertion must borrow array mutably and consume incoming owner", f.Parameters)
			}
			for _, i := range []int{0, last} {
				bad := ownedArrayInsertModule(op)
				bad.Functions[3].Parameters[i].Ownership = OwnershipBorrow
				if err := Validate(bad); err == nil {
					t.Fatal("readonly argument accepted", i)
				}
			}
			for _, edit := range []func(*Expression){
				func(e *Expression) { e.Arguments = nil },
				func(e *Expression) { e.Type = TypeI64 },
				func(e *Expression) { e.Target = "unrelated" },
				func(e *Expression) { e.TypeArguments = []Type{TypeI64} },
				func(e *Expression) { e.Arguments[len(e.Arguments)-1].Type = OwnedScalarType(TypeBool) },
			} {
				e := *f.Body[0].Value
				e.Arguments = append([]Expression(nil), e.Arguments...)
				edit(&e)
				if err := validateOwnedArrayAccess(e); err == nil {
					t.Fatal("malformed insertion accepted", e)
				}
			}
		})
	}
}
