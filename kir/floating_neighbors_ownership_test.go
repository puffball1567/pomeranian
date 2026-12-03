package kir

import "testing"

func TestFloatingNeighborOwnershipSequencing(t *testing.T) {
	ownerType := OwnedScalarType(TypeI64)
	owner := ownedVar("owner", ownerType)
	functions := map[string]Function{}
	for name, mode := range map[string]OwnershipMode{"read": OwnershipBorrow, "mutate": OwnershipBorrowMut, "consume": OwnershipConsume} {
		functions[name] = Function{Symbol: name, Parameters: []Value{{Name: "value", Type: ownerType, Ownership: mode}}, Result: TypeF64}
	}
	functions["pair"] = Function{Symbol: "pair", Parameters: []Value{{Name: "left", Type: ownerType, Ownership: OwnershipBorrowMut}, {Name: "right", Type: ownerType, Ownership: OwnershipBorrow}}, Result: TypeF64}
	call := func(name string) Expression { return ownedCall(name, TypeF64, owner) }
	staged := func(a, b Expression) Expression {
		return Expression{Op: "float-neighbor", Operator: "next-after", Type: TypeF64, Arguments: []Expression{a, b}}
	}
	mutate, read, consume := call("mutate"), call("read"), call("consume")
	constant := Expression{Op: "constant", Type: TypeF64, Value: "1.0"}
	for _, tc := range []struct {
		name                              string
		e                                 Expression
		reject, moved, readOnly, observed bool
	}{
		{"sequential mutation", staged(mutate, mutate), false, false, false, false},
		{"nested stages", staged(staged(mutate, read), mutate), false, false, false, false},
		{"read then consume", staged(read, consume), false, true, false, false},
		{"consume then scalar", staged(consume, constant), false, true, false, false},
		{"consume then read", staged(consume, read), true, false, false, false},
		{"consume twice", staged(consume, consume), true, false, false, false},
		{"same call aliases", staged(ownedCall("pair", TypeF64, owner, owner), constant), true, false, false, false},
		{"enclosing alias", Expression{Op: "binary", Operator: "+", Type: TypeF64, Arguments: []Expression{staged(mutate, mutate), read}}, true, false, false, false},
		{"readonly owner", staged(mutate, mutate), true, false, true, false},
		{"live reference", staged(mutate, mutate), true, false, false, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			flow := ownershipFlow{types: map[string]Type{"owner": ownerType}, modes: map[string]OwnershipMode{"owner": OwnershipValue}, moved: map[string]bool{}, readOnly: map[string]bool{"owner": tc.readOnly}, references: map[string]referenceOrigins{}}
			if tc.observed {
				flow.references["view"] = referenceOrigins{"owner"}
			}
			err := validateOwnershipValue(tc.e, &flow, functions)
			if (err != nil) != tc.reject {
				t.Fatal("ownership sequence", err)
			}
			if !tc.reject && flow.moved["owner"] != tc.moved {
				t.Fatal("lost transfer state")
			}
		})
	}
}
