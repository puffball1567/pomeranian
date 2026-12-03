package kir

import "testing"

func TestGenericFixedArrayTypes(t *testing.T) {
	parameter := ParameterType("T")
	typ := ArrayType(2, ArrayType(3, parameter))
	if !validFunctionType(typ, map[string]bool{"T": true}) {
		t.Fatal("nested fixed array of a declared type parameter was rejected")
	}
	if validFunctionType(typ, nil) {
		t.Fatal("nested fixed array with an undeclared type parameter was accepted")
	}
	if got, want := substituteType(typ, map[string]Type{"T": TypeI64}), ArrayType(2, ArrayType(3, TypeI64)); got != want {
		t.Fatalf("nested fixed-array substitution = %s, want %s", got, want)
	}
	if !isDynamicArray(DynamicArrayType(parameter)) || substituteType(DynamicArrayType(parameter), map[string]Type{"T": TypeBool}) != DynamicArrayType(TypeBool) {
		t.Fatal("dynamic-array element type parameter validation or substitution failed")
	}
	funcParameter := Value{Name: "items", Type: DynamicArrayType(parameter)}
	read := Expression{Op: "dynamic-read", Type: dynamicArrayResult(parameter), Arguments: []Expression{{Op: "variable", Type: funcParameter.Type, Name: funcParameter.Name}, {Op: "constant", Type: TypeI64, Value: "0"}}}
	if err := validateDynamicArray(read); err != nil {
		t.Fatalf("generic dynamic-array access result record rejected: %v", err)
	}
	if got, want := substituteType(read.Type, map[string]Type{"T": TypeBool}), dynamicArrayResult(TypeBool); got != want {
		t.Fatalf("generic record substitution = %s, want %s", got, want)
	}
	write := read
	write.Op = "dynamic-write"
	write.Type = dynamicArrayResult(funcParameter.Type)
	write.Arguments = append(write.Arguments, Expression{Op: "variable", Type: parameter, Name: "value"})
	if err := validateDynamicArray(write); err != nil {
		t.Fatalf("generic dynamic-array write result record rejected: %v", err)
	}
	if got, want := substituteType(write.Type, map[string]Type{"T": TypeBool}), dynamicArrayResult(DynamicArrayType(TypeBool)); got != want {
		t.Fatalf("nested generic record substitution = %s, want %s", got, want)
	}
}
