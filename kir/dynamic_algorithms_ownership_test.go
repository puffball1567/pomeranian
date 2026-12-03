package kir

import "testing"

func TestDynamicAlgorithmOwnershipBoundary(t *testing.T) {
	ownerType := OwnedScalarType(TypeI64)
	owner := ownedVar("owner", ownerType)
	array := DynamicArrayType(TypeI64)
	functions := map[string]Function{}
	for _, spec := range []struct {
		name   string
		result Type
		mode   OwnershipMode
	}{
		{"input", array, OwnershipBorrow},
		{"read", TypeI64, OwnershipBorrow},
		{"mutate", TypeI64, OwnershipBorrowMut},
		{"consume", TypeI64, OwnershipConsume},
	} {
		functions[spec.name] = Function{Symbol: spec.name, Result: spec.result, Parameters: []Value{{Name: "owner", Type: ownerType, Ownership: spec.mode}}}
	}
	input := ownedCall("input", array, owner)
	callback := Expression{Op: "function-ref", Target: "fold", Type: FunctionType([]Type{TypeI64, TypeI64}, TypeI64)}
	for _, seed := range []string{"read", "mutate", "consume"} {
		flow := ownershipFlow{types: map[string]Type{"owner": ownerType}, modes: map[string]OwnershipMode{"owner": OwnershipValue}, moved: map[string]bool{}, readOnly: map[string]bool{}, references: map[string]referenceOrigins{}}
		fold := Expression{Op: "array-reduce", Type: TypeI64, Arguments: []Expression{input, callback, ownedCall(seed, TypeI64, owner)}}
		err := validateOwnershipValue(fold, &flow, functions)
		if err != nil {
			t.Fatal("independent input snapshot did not finish before eager seed", seed, err)
		}
	}
	flow := ownershipFlow{types: map[string]Type{"owner": ownerType}, modes: map[string]OwnershipMode{"owner": OwnershipValue}, moved: map[string]bool{}, readOnly: map[string]bool{}, references: map[string]referenceOrigins{}}
	fold := Expression{Op: "array-reduce", Type: TypeI64, Arguments: []Expression{input, callback, {Op: "constant", Type: TypeI64, Value: "0"}}}
	outer := effectBinary("+", TypeI64, fold, ownedCall("consume", TypeI64, owner))
	if err := validateOwnershipValue(outer, &flow, functions); err == nil {
		t.Fatal("algorithm hid its borrow from enclosing expression")
	}
	flow.moved["owner"] = true
	if err := validateOwnershipValue(fold, &flow, functions); err == nil {
		t.Fatal("algorithm forgot prior consumption")
	}
}
