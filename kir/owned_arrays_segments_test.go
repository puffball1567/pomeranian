package kir

import "testing"

func ownedArraySegmentModule(op string, full bool) Module {
	m := ownedArrayModule()
	f := &m.Functions[3]
	f.Parameters = f.Parameters[:1]
	args := []Expression{ownedVar("xs", f.Parameters[0].Type)}
	names := []string{"start"}
	if full && op != "dynamic-box-rotate-at" {
		names = append(names, "end")
	}
	for _, name := range names {
		f.Parameters = append(f.Parameters, Value{Name: name, Type: TypeI64})
		args = append(args, ownedVar(name, TypeI64))
	}
	f.Result = TypeI64
	if op == "dynamic-box-extract-range" {
		f.Result = f.Parameters[0].Type
	}
	f.Body = []Statement{ownedReturn(Expression{Op: op, Type: f.Result, Arguments: args})}
	return m
}
func TestOwnedArraySegmentContracts(t *testing.T) {
	for _, op := range []string{"dynamic-box-extract-range", "dynamic-box-erase-range", "dynamic-box-rotate-at"} {
		for _, full := range []bool{false, true} {
			m := ownedArraySegmentModule(op, full)
			data, _, err := Encode(m)
			if err != nil {
				t.Fatal(op, err)
			}
			decoded, err := Decode(data)
			if err != nil {
				t.Fatal(err)
			}
			if _, err = EmitCPP(decoded); err != nil {
				t.Fatal(op, err)
			}
			f := InferOwnership(m).Functions[3]
			if f.Parameters[0].Ownership != OwnershipBorrowMut {
				t.Fatal("receiver must be mutably borrowed", op)
			}
			for _, edit := range []func(*Expression){func(e *Expression) { e.Arguments = nil }, func(e *Expression) { e.Type = TypeBool }, func(e *Expression) { e.Target = "metadata" }, func(e *Expression) { e.TypeArguments = []Type{TypeI64} }, func(e *Expression) { e.Arguments[0].Type = DynamicArrayType(TypeI64) }, func(e *Expression) { e.Arguments[1].Type = TypeU64 }, func(e *Expression) {
				e.Arguments = append(e.Arguments, Expression{Op: "constant", Type: TypeString, Value: "bad"})
			}} {
				e := *f.Body[0].Value
				e.Arguments = append([]Expression(nil), e.Arguments...)
				edit(&e)
				if err := validateOwnedArrayAccess(e); err == nil {
					t.Fatal("malformed segment accepted", op, e)
				}
			}
		}
	}
}
func TestOwnedArraySegmentOwnership(t *testing.T) {
	array := DynamicArrayType(OwnedScalarType(TypeI64))
	xs := ownedVar("xs", array)
	c := ownedVar("c", OwnedScalarType(TypeI64))
	fs := callbackStageFunctions()
	fs["peek"] = Function{Symbol: "peek", Result: TypeI64, Parameters: []Value{{Name: "xs", Type: array, Ownership: OwnershipBorrow}}}
	for _, op := range []string{"dynamic-box-extract-range", "dynamic-box-erase-range", "dynamic-box-rotate-at"} {
		e := *ownedArraySegmentModule(op, false).Functions[3].Body[0].Value
		e.Arguments[1] = ownedCall("peek", TypeI64, xs)
		flow := callbackStageFlow()
		if err := validateOwnershipValue(e, &flow, fs); err != nil {
			t.Fatal("completed snapshot", op, err)
		}
		for _, edit := range []func(*ownershipFlow){func(f *ownershipFlow) { f.readOnly["xs"] = true }, func(f *ownershipFlow) { f.references["saved"] = referenceOrigins{"xs"} }, func(f *ownershipFlow) { f.moved["xs"] = true }} {
			flow = callbackStageFlow()
			edit(&flow)
			if err := validateOwnershipValue(e, &flow, fs); err == nil {
				t.Fatal("invalid receiver accepted", op)
			}
		}
		e.Arguments[1] = ownedCall("edit", TypeI64, xs)
		flow = callbackStageFlow()
		if err := validateOwnershipValue(e, &flow, fs); err == nil {
			t.Fatal("held receiver mutated during preparation", op)
		}
		e.Arguments = []Expression{ownedCall("make", array, c), ownedCall("context", TypeI64, c)}
		flow = callbackStageFlow()
		if err := validateOwnershipValue(e, &flow, fs); err != nil {
			t.Fatal("independent preparation stages", op, err)
		}
	}
}
