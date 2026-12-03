package kir

import "testing"

func TestBitTransformOwnershipStaging(t *testing.T) {
	for _, typ := range []Type{TypeU8, NativeEnumType("enums.hpp", "native::Mode", TypeU8)} {
		for _, op := range []string{"rotateLeft", "rotateRight"} {
			box := OwnedScalarType(TypeI64)
			c := ownedVar("c", box)
			functions := map[string]Function{
				"left":  {Symbol: "left", Result: typ, Parameters: []Value{{Name: "c", Type: box, Ownership: OwnershipBorrowMut}}},
				"right": {Symbol: "right", Result: TypeI64, Parameters: []Value{{Name: "c", Type: box, Ownership: OwnershipBorrowMut}}},
				"outer": {Symbol: "outer", Result: TypeI64, Parameters: []Value{{Name: "v", Type: typ}, {Name: "n", Type: TypeI64}}},
			}
			e := Expression{Op: "bit-transform", Operator: op, Type: typ, Arguments: []Expression{ownedCall("left", typ, c), ownedCall("right", TypeI64, c)}}
			flow := callbackStageFlow()
			if err := validateOwnershipValue(e, &flow, functions); err != nil {
				t.Fatal("completed rotation operand borrows", typ, op, err)
			}
			flow = callbackStageFlow()
			if validateOwnershipValue(ownedCall("outer", TypeI64, e, ownedRead(c)), &flow, functions) == nil {
				t.Fatal("rotation hid enclosing mutable alias", typ, op)
			}
			left := functions["left"]
			left.Parameters[0].Ownership = OwnershipConsume
			functions["left"] = left
			flow = callbackStageFlow()
			if validateOwnershipValue(e, &flow, functions) == nil {
				t.Fatal("rotation reused a consumed context", typ, op)
			}
			left.Parameters[0].Ownership = OwnershipBorrowMut
			functions["left"] = left
			right := functions["right"]
			right.Parameters[0].Ownership = OwnershipConsume
			functions["right"] = right
			flow = callbackStageFlow()
			if err := validateOwnershipValue(e, &flow, functions); err != nil {
				t.Fatal("finished value snapshot must survive final context consumption", typ, op, err)
			}
			if validateOwnershipValue(ownedRead(c), &flow, functions) == nil {
				t.Fatal("consuming rotation count lost moved state", typ, op)
			}
			if needsCPPSequencing(e, map[string]bool{"left": true, "right": true}) {
				t.Fatal("bit transform stages its own operands", typ, op)
			}
		}
	}
}
