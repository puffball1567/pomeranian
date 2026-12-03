package kir

import "testing"

func TestDynamicSpliceOwnershipSequencing(t *testing.T) {
	ownerType, array := OwnedScalarType(TypeI64), DynamicArrayType(TypeI64)
	owner := ownedVar("owner", ownerType)
	functions := map[string]Function{}
	for name, mode := range map[string]OwnershipMode{"read": OwnershipBorrow, "mutate": OwnershipBorrowMut, "consume": OwnershipConsume} {
		for _, resultArray := range []bool{false, true} {
			symbol, result := name, TypeI64
			if resultArray {
				symbol += "Array"
				result = array
			}
			functions[symbol] = Function{Symbol: symbol, Parameters: []Value{{Name: "owner", Type: ownerType, Ownership: mode}}, Result: result}
		}
	}
	for _, test := range []struct {
		first, second                     string
		reject, moved, readOnly, observed bool
	}{
		{"mutate", "mutate", false, false, false, false}, {"read", "consume", false, true, false, false}, {"consume", "read", true, false, false, false}, {"consume", "consume", true, false, false, false}, {"read", "mutate", true, false, true, false}, {"read", "mutate", true, false, false, true},
	} {
		for operand := 1; operand <= 4; operand++ {
			flow := ownershipFlow{types: map[string]Type{"owner": ownerType}, modes: map[string]OwnershipMode{"owner": OwnershipValue}, moved: map[string]bool{}, readOnly: map[string]bool{"owner": test.readOnly}, references: map[string]referenceOrigins{}}
			if test.observed {
				flow.references["view"] = referenceOrigins{"owner"}
			}
			zero := Expression{Op: "constant", Type: TypeI64, Value: "0"}
			e := Expression{Op: "dynamic-splice", Type: array, Arguments: []Expression{ownedCall(test.first+"Array", array, owner), zero, zero, zero, zero}}
			e.Arguments[operand] = ownedCall(test.second, TypeI64, owner)
			if err := validateDynamicCollection(e); err != nil {
				t.Fatal(err)
			}
			err := validateOwnershipValue(e, &flow, functions)
			if (err != nil) != test.reject {
				t.Fatal(test, operand, err)
			}
			if !test.reject && flow.moved["owner"] != test.moved {
				t.Fatal("lost moved state")
			}
		}
	}
	zero := Expression{Op: "constant", Type: TypeI64, Value: "0"}
	e := Expression{Op: "dynamic-splice", Type: array, Arguments: []Expression{ownedCall("readArray", array, owner), zero, zero}}
	outer := effectBinary("+", TypeI64, Expression{Op: "dynamic-len", Type: TypeI64, Arguments: []Expression{e}}, ownedCall("consume", TypeI64, owner))
	flow := ownershipFlow{types: map[string]Type{"owner": ownerType}, modes: map[string]OwnershipMode{"owner": OwnershipValue}, moved: map[string]bool{}, readOnly: map[string]bool{}, references: map[string]referenceOrigins{}}
	if validateOwnershipValue(outer, &flow, functions) == nil {
		t.Fatal("splice hid enclosing owner conflict")
	}
}
