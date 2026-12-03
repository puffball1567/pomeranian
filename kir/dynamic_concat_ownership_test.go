package kir

import "testing"

func TestDynamicConcatOwnershipSequencing(t *testing.T) {
	ownerType, collection := OwnedScalarType(TypeI64), DynamicArrayType(TypeI64)
	owner := ownedVar("owner", ownerType)
	functions := map[string]Function{}
	for name, mode := range map[string]OwnershipMode{"read": OwnershipBorrow, "mutate": OwnershipBorrowMut, "consume": OwnershipConsume} {
		functions[name] = Function{Symbol: name, Parameters: []Value{{Name: "owner", Type: ownerType, Ownership: mode}}, Result: collection}
	}
	for _, test := range []struct {
		name, first, second               string
		reject, moved, readOnly, observed bool
	}{
		{"ordered mutation", "mutate", "mutate", false, false, false, false},
		{"read then consume", "read", "consume", false, true, false, false},
		{"consume then read", "consume", "read", true, false, false, false},
		{"double consume", "consume", "consume", true, false, false, false},
		{"read-only owner", "mutate", "mutate", true, false, true, false},
		{"observed owner", "mutate", "mutate", true, false, false, true},
	} {
		t.Run(test.name, func(t *testing.T) {
			flow := ownershipFlow{types: map[string]Type{"owner": ownerType}, modes: map[string]OwnershipMode{"owner": OwnershipValue}, moved: map[string]bool{}, readOnly: map[string]bool{"owner": test.readOnly}, references: map[string]referenceOrigins{}}
			if test.observed {
				flow.references["view"] = referenceOrigins{"owner"}
			}
			call := func(name string) Expression {
				return Expression{Op: "call", Target: name, Type: collection, Arguments: []Expression{owner}}
			}
			value := Expression{Op: "dynamic-concat", Type: collection, Arguments: []Expression{call(test.first), call(test.second)}}
			if err := validateDynamicArray(value); err != nil {
				t.Fatal(err)
			}
			err := validateOwnershipValue(value, &flow, functions)
			if (err != nil) != test.reject {
				t.Fatal(err)
			}
			if !test.reject && flow.moved["owner"] != test.moved {
				t.Fatal("lost moved state")
			}
		})
	}
}
