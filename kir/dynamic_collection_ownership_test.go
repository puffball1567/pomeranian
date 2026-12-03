package kir

import "testing"

func TestDynamicCollectionOwnershipSequencing(t *testing.T) {
	ownerType, collection := OwnedScalarType(TypeI64), DynamicArrayType(TypeI64)
	owner := Expression{Op: "variable", Name: "owner", Type: ownerType}
	array := Expression{Op: "variable", Name: "values", Type: collection}
	functions := map[string]Function{}
	for name, mode := range map[string]OwnershipMode{"read": OwnershipBorrow, "mutate": OwnershipBorrowMut, "consume": OwnershipConsume} {
		functions[name] = Function{Symbol: name, Parameters: []Value{{Name: "value", Type: ownerType, Ownership: mode}}, Result: TypeI64}
	}
	call := func(name string) Expression {
		return Expression{Op: "call", Target: name, Type: TypeI64, Arguments: []Expression{owner}}
	}
	for _, op := range []string{"dynamic-slice", "dynamic-index-of", "dynamic-last-index-of", "dynamic-includes"} {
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
			t.Run(op+"/"+test.name, func(t *testing.T) {
				flow := ownershipFlow{types: map[string]Type{"owner": ownerType, "values": collection}, modes: map[string]OwnershipMode{"owner": OwnershipValue}, moved: map[string]bool{}, readOnly: map[string]bool{"owner": test.readOnly}, references: map[string]referenceOrigins{}}
				if test.observed {
					flow.references["view"] = referenceOrigins{"owner"}
				}
				result := TypeI64
				if op == "dynamic-slice" {
					result = collection
				}
				if op == "dynamic-includes" {
					result = TypeBool
				}
				e := Expression{Op: op, Type: result, Arguments: []Expression{array, call(test.first), call(test.second)}}
				err := validateOwnershipValue(e, &flow, functions)
				if (err != nil) != test.reject {
					t.Fatal(err)
				}
				if !test.reject && flow.moved["owner"] != test.moved {
					t.Fatal("lost moved state")
				}
			})
		}
	}
}
