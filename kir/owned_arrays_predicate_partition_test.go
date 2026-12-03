package kir

import "testing"

func ownedArrayPredicateModule(op string, indexed bool) Module {
	m := ownedArrayCallbackModule(op, indexed)
	if op == "dynamic-box-extract-if" {
		f := &m.Functions[3]
		f.Result = f.Parameters[0].Type
		f.Body[0].Value.Type = f.Result
	}
	return m
}
func TestOwnedArrayPredicatePartitionContracts(t *testing.T) {
	for _, op := range []string{"dynamic-box-extract-if", "dynamic-box-remove-if"} {
		for _, indexed := range []bool{false, true} {
			m := ownedArrayPredicateModule(op, indexed)
			data, _, err := Encode(m)
			if err != nil {
				t.Fatal(op, err)
			}
			decoded, err := Decode(data)
			if err != nil {
				t.Fatal(err)
			}
			if _, err = EmitCPP(decoded); err != nil {
				t.Fatal(err)
			}
			f := InferOwnership(m).Functions[3]
			if f.Parameters[0].Ownership != OwnershipBorrowMut {
				t.Fatal("receiver must be mutably borrowed", op)
			}
			for _, edit := range []func(*Expression){func(e *Expression) { e.Arguments = nil }, func(e *Expression) { e.Type = TypeBool }, func(e *Expression) { e.Target = "metadata" }, func(e *Expression) { e.TypeArguments = []Type{TypeI64} }, func(e *Expression) { e.Arguments[0].Type = DynamicArrayType(TypeI64) }, func(e *Expression) {
				e.Arguments[1] = Expression{Op: "variable", Type: e.Arguments[1].Type, Name: "nullable"}
			}, func(e *Expression) { e.Arguments[1].Type = FunctionType([]Type{TypeI64}, TypeI64) }, func(e *Expression) { e.Arguments = append(e.Arguments, ownedVar("capture", OwnedScalarType(TypeI64))) }} {
				e := *f.Body[0].Value
				e.Arguments = append([]Expression(nil), e.Arguments...)
				edit(&e)
				if err := validateOwnedArrayAccess(e); err == nil {
					t.Fatal("malformed predicate partition accepted", op, e)
				}
			}
		}
	}
}
func TestOwnedArrayPredicatePartitionStaging(t *testing.T) {
	box := OwnedScalarType(TypeI64)
	array := DynamicArrayType(box)
	xs := ownedVar("xs", array)
	c := ownedVar("c", box)
	callbackType := FunctionType([]Type{TypeI64, TypeI64}, TypeBool)
	callback := Expression{Op: "function-ref", Type: callbackType, Target: "predicate"}
	fs := callbackStageFunctions()
	fs["predicate"] = Function{Symbol: "predicate", Result: TypeBool, Parameters: []Value{{Name: "capture", Type: TypeI64}, {Name: "value", Type: TypeI64}}}
	fs["peek"] = Function{Symbol: "peek", Result: TypeI64, Parameters: []Value{{Name: "xs", Type: array, Ownership: OwnershipBorrow}}}
	for _, op := range []string{"dynamic-box-extract-if", "dynamic-box-remove-if"} {
		result := TypeI64
		if op == "dynamic-box-extract-if" {
			result = array
		}
		e := Expression{Op: op, Type: result, Arguments: []Expression{xs, callback, ownedCall("peek", TypeI64, xs)}}
		flow := callbackStageFlow()
		if err := validateOwnershipValue(e, &flow, fs); err != nil {
			t.Fatal("completed scalar capture", op, err)
		}
		for _, edit := range []func(*ownershipFlow){func(f *ownershipFlow) { f.readOnly["xs"] = true }, func(f *ownershipFlow) { f.references["saved"] = referenceOrigins{"xs"} }, func(f *ownershipFlow) { f.moved["xs"] = true }} {
			flow = callbackStageFlow()
			edit(&flow)
			if err := validateOwnershipValue(e, &flow, fs); err == nil {
				t.Fatal("invalid receiver", op)
			}
		}
		bad := e
		bad.Arguments = append([]Expression(nil), e.Arguments...)
		bad.Arguments[2] = ownedCall("edit", TypeI64, xs)
		flow = callbackStageFlow()
		if err := validateOwnershipValue(bad, &flow, fs); err == nil {
			t.Fatal("capture mutated retained receiver")
		}
		e.Arguments = []Expression{ownedCall("make", array, c), callback, ownedCall("context", TypeI64, c)}
		flow = callbackStageFlow()
		if err := validateOwnershipValue(e, &flow, fs); err != nil {
			t.Fatal("independent factory/capture stages", op, err)
		}
	}
}
