package kir

import "testing"

func TestDynamicExtractOwnershipSequencing(t *testing.T) {
	ownerType, arrayType := OwnedScalarType(TypeI64), DynamicArrayType(TypeI64)
	owner := ownedVar("owner", ownerType)
	functions := map[string]Function{}
	for name, mode := range map[string]OwnershipMode{"read": OwnershipBorrow, "mutate": OwnershipBorrowMut, "consume": OwnershipConsume} {
		for _, array := range []bool{false, true} {
			symbol := name
			result := TypeI64
			if array {
				symbol += "Array"
				result = arrayType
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
		flow := ownershipFlow{types: map[string]Type{"owner": ownerType}, modes: map[string]OwnershipMode{"owner": OwnershipValue}, moved: map[string]bool{}, readOnly: map[string]bool{"owner": test.readOnly}, references: map[string]referenceOrigins{}}
		if test.observed {
			flow.references["view"] = referenceOrigins{"owner"}
		}
		e := Expression{Op: "dynamic-remove", Type: dynamicExtractResult(TypeI64), Arguments: []Expression{ownedCall(test.first+"Array", arrayType, owner), ownedCall(test.second, TypeI64, owner)}}
		if err := validateDynamicCollection(e); err != nil {
			t.Fatal(err)
		}
		err := validateOwnershipValue(e, &flow, functions)
		if (err != nil) != test.reject {
			t.Fatal(test, err)
		}
		if !test.reject && flow.moved["owner"] != test.moved {
			t.Fatal("lost moved state", test)
		}
	}
	for _, op := range []string{"dynamic-pop", "dynamic-shift", "dynamic-remove"} {
		e := Expression{Op: op, Type: dynamicExtractResult(TypeI64), Arguments: []Expression{ownedCall("readArray", arrayType, owner)}}
		if op == "dynamic-remove" {
			e.Arguments = append(e.Arguments, Expression{Op: "constant", Type: TypeI64, Value: "0"})
		}
		ok := Expression{Op: "record-field", Name: "ok", Type: TypeBool, Arguments: []Expression{e}}
		outer := effectBinary("+", TypeI64, selectValue(ok, Expression{Op: "constant", Type: TypeI64, Value: "1"}, Expression{Op: "constant", Type: TypeI64, Value: "0"}), ownedCall("consume", TypeI64, owner))
		flow := ownershipFlow{types: map[string]Type{"owner": ownerType}, modes: map[string]OwnershipMode{"owner": OwnershipValue}, moved: map[string]bool{}, readOnly: map[string]bool{}, references: map[string]referenceOrigins{}}
		if validateOwnershipValue(outer, &flow, functions) == nil {
			t.Fatal("extraction hid enclosing owner conflict", op)
		}
	}
}
