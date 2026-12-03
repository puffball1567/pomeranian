package kir

import "testing"

func ownedArrayRangeModule(op string, full bool) Module {
	m := ownedArrayModule()
	f := &m.Functions[3]
	f.Parameters = f.Parameters[:1]
	args := []Expression{ownedVar("xs", f.Parameters[0].Type)}
	names := []string{}
	if op == "dynamic-box-fill" {
		names = []string{"value"}
		if full {
			names = append(names, "start", "end")
		}
	}
	if op == "dynamic-box-copy-within" {
		names = []string{"target", "start"}
		if full {
			names = append(names, "end")
		}
	}
	for _, name := range names {
		f.Parameters = append(f.Parameters, Value{Name: name, Type: TypeI64})
		args = append(args, ownedVar(name, TypeI64))
	}
	e := Expression{Op: op, Type: TypeI64, Arguments: args}
	f.Result = TypeI64
	f.Body = []Statement{ownedReturn(e)}
	return m
}
func TestOwnedArrayRangeContracts(t *testing.T) {
	for _, op := range []string{"dynamic-box-fill", "dynamic-box-copy-within", "dynamic-box-reverse"} {
		for _, full := range []bool{false, true} {
			m := ownedArrayRangeModule(op, full)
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
				t.Fatal("range operation must mutably borrow", op)
			}
			for _, edit := range []func(*Expression){func(e *Expression) { e.Arguments = nil }, func(e *Expression) { e.Type = TypeBool }, func(e *Expression) { e.Target = "metadata" }, func(e *Expression) { e.TypeArguments = []Type{TypeI64} }, func(e *Expression) { e.Arguments[0].Type = DynamicArrayType(TypeI64) }, func(e *Expression) {
				e.Arguments = append(e.Arguments, Expression{Op: "constant", Type: TypeString, Value: "bad"})
			}} {
				e := *f.Body[0].Value
				e.Arguments = append([]Expression(nil), e.Arguments...)
				edit(&e)
				if err := validateOwnedArrayAccess(e); err == nil {
					t.Fatal("malformed range accepted", op, e)
				}
			}
		}
	}
}
func TestOwnedArrayRangeOwnershipStaging(t *testing.T) {
	box := OwnedScalarType(TypeI64)
	array := DynamicArrayType(box)
	c := ownedVar("c", box)
	xs := ownedVar("xs", array)
	fs := callbackStageFunctions()
	fs["peek"] = Function{Symbol: "peek", Result: TypeI64, Parameters: []Value{{Name: "xs", Type: array, Ownership: OwnershipBorrow}}}
	fs["outside"] = Function{Symbol: "outside", Result: TypeI64, Parameters: []Value{{Name: "n", Type: TypeI64}, {Name: "value", Type: TypeI64}}}
	e := Expression{Op: "dynamic-box-fill", Type: TypeI64, Arguments: []Expression{ownedCall("make", array, c), ownedCall("context", TypeI64, c), ownedCall("context", TypeI64, c), ownedCall("context", TypeI64, c)}}
	flow := callbackStageFlow()
	if err := validateOwnershipValue(e, &flow, fs); err != nil {
		t.Fatal("independent preparation stages must finish borrows", err)
	}
	self := Expression{Op: "dynamic-box-fill", Type: TypeI64, Arguments: []Expression{xs, ownedCall("peek", TypeI64, xs)}}
	flow = callbackStageFlow()
	if err := validateOwnershipValue(self, &flow, fs); err != nil {
		t.Fatal("scalar observation must finish before mutation", err)
	}
	bad := self
	bad.Arguments = append([]Expression(nil), self.Arguments...)
	bad.Arguments[1] = ownedCall("edit", TypeI64, xs)
	flow = callbackStageFlow()
	if err := validateOwnershipValue(bad, &flow, fs); err == nil {
		t.Fatal("held input mutated during scalar preparation")
	}
	flow = callbackStageFlow()
	flow.readOnly["xs"] = true
	if err := validateOwnershipValue(self, &flow, fs); err == nil {
		t.Fatal("read-only input became mutable")
	}
	flow = callbackStageFlow()
	flow.references["saved"] = referenceOrigins{"xs"}
	if err := validateOwnershipValue(self, &flow, fs); err == nil {
		t.Fatal("live observation escaped mutation guard")
	}
	outer := ownedCall("outside", TypeI64, self, ownedCall("peek", TypeI64, xs))
	flow = callbackStageFlow()
	if err := validateOwnershipValue(outer, &flow, fs); err == nil {
		t.Fatal("outer unstaged aliases were hidden")
	}
	makeValue := fs["make"]
	makeValue.Parameters = append([]Value(nil), makeValue.Parameters...)
	makeValue.Parameters[0].Ownership = OwnershipConsume
	fs["make"] = makeValue
	flow = callbackStageFlow()
	if err := validateOwnershipValue(e, &flow, fs); err == nil {
		t.Fatal("input factory consumption must precede later operands")
	}
}
