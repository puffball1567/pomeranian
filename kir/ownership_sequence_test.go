package kir

import "testing"

func TestFloatingMinMaxOwnershipSequencing(t *testing.T) {
	ownerType := OwnedScalarType(TypeI64)
	owner := Expression{Op: "variable", Name: "owner", Type: ownerType}
	functions := map[string]Function{}
	for name, mode := range map[string]OwnershipMode{"read": OwnershipBorrow, "mutate": OwnershipBorrowMut, "consume": OwnershipConsume} {
		functions[name] = Function{Symbol: name, Parameters: []Value{{Name: "value", Type: ownerType, Ownership: mode}}, Result: TypeF64}
	}
	functions["pair"] = Function{Symbol: "pair", Parameters: []Value{{Name: "left", Type: ownerType, Ownership: OwnershipBorrowMut}, {Name: "right", Type: ownerType, Ownership: OwnershipBorrow}}, Result: TypeF64}
	call := func(name string) Expression {
		return Expression{Op: "call", Target: name, Type: TypeF64, Arguments: []Expression{owner}}
	}
	constant := Expression{Op: "constant", Type: TypeF64, Value: "1.0"}
	mutate, read, consume := call("mutate"), call("read"), call("consume")
	staged := minMax("min", TypeF64, mutate, mutate)
	for _, test := range []struct {
		name                              string
		expression                        Expression
		reject, moved, readOnly, observed bool
	}{
		{"sequential mutable borrows", staged, false, false, false, false},
		{"nested stages", minMax("max", TypeF64, staged, mutate), false, false, false, false},
		{"read then consume", minMax("min", TypeF64, read, consume), false, true, false, false},
		{"consume then unrelated scalar", minMax("max", TypeF64, consume, constant), false, true, false, false},
		{"consume then read", minMax("min", TypeF64, consume, read), true, false, false, false},
		{"consume twice", minMax("min", TypeF64, consume, consume), true, false, false, false},
		{"same-call conflict", minMax("max", TypeF64, Expression{Op: "call", Target: "pair", Type: TypeF64, Arguments: []Expression{owner, owner}}, constant), true, false, false, false},
		{"enclosing alias conflict", Expression{Op: "binary", Operator: "+", Type: TypeF64, Arguments: []Expression{staged, mutate}}, true, false, false, false},
		{"readonly mutation", staged, true, false, true, false},
		{"live reference", staged, true, false, false, true},
	} {
		t.Run(test.name, func(t *testing.T) {
			flow := ownershipFlow{types: map[string]Type{"owner": ownerType}, modes: map[string]OwnershipMode{"owner": OwnershipValue}, moved: map[string]bool{}, readOnly: map[string]bool{"owner": test.readOnly}, references: map[string]referenceOrigins{}}
			if test.observed {
				flow.references["view"] = referenceOrigins{"owner"}
			}
			err := validateOwnershipValue(test.expression, &flow, functions)
			if (err != nil) != test.reject {
				t.Fatal("ownership sequence", err)
			}
			if !test.reject && flow.moved["owner"] != test.moved {
				t.Fatal("lost ownership transfer state")
			}
		})
	}
}
