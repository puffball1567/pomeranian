package kir

import "testing"

func ownedArrayComparisonModule(op string) Module {
	m := ownedArrayModule()
	f := &m.Functions[3]
	f.Parameters = f.Parameters[:1]
	f.Parameters = append(f.Parameters, Value{Name: "other", Type: f.Parameters[0].Type})
	f.Result = TypeBool
	e := Expression{Op: op, Type: TypeBool, Arguments: []Expression{ownedVar("xs", f.Parameters[0].Type), ownedVar("other", f.Parameters[1].Type)}}
	f.Body = []Statement{ownedReturn(e)}
	return m
}

func TestOwnedArrayComparisonContracts(t *testing.T) {
	for _, op := range []string{"dynamic-box-equal", "dynamic-box-starts-with", "dynamic-box-ends-with"} {
		m := ownedArrayComparisonModule(op)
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
		if f.Parameters[0].Ownership != OwnershipBorrow || f.Parameters[1].Ownership != OwnershipBorrow {
			t.Fatal("both arrays must be borrowed", op, f.Parameters)
		}
		for _, edit := range []func(*Expression){
			func(e *Expression) { e.Arguments = nil }, func(e *Expression) { e.Type = TypeI64 },
			func(e *Expression) { e.Target = "unrelated" }, func(e *Expression) { e.TypeArguments = []Type{TypeI64} },
			func(e *Expression) { e.Arguments[1].Type = DynamicArrayType(OwnedScalarType(TypeU64)) },
			func(e *Expression) { e.Arguments[0].Type = DynamicArrayType(TypeI64) },
			func(e *Expression) { e.Arguments = append(e.Arguments, e.Arguments[0]) },
		} {
			e := *f.Body[0].Value
			e.Arguments = append([]Expression(nil), e.Arguments...)
			edit(&e)
			if err := validateOwnedArrayAccess(e); err == nil {
				t.Fatal("malformed comparison accepted", op, e)
			}
		}
	}
}

func TestOwnedArrayComparisonStaging(t *testing.T) {
	for _, op := range []string{"dynamic-box-equal", "dynamic-box-starts-with", "dynamic-box-ends-with"} {
		box := OwnedScalarType(TypeI64)
		array := DynamicArrayType(box)
		c := ownedVar("c", box)
		fs := callbackStageFunctions()
		e := Expression{Op: op, Type: TypeBool, Arguments: []Expression{ownedCall("make", array, c), ownedCall("make", array, c)}}
		flow := callbackStageFlow()
		if err := validateOwnershipValue(e, &flow, fs); err != nil {
			t.Fatal("independent factories retained transient borrows", op, err)
		}
		e.Arguments = []Expression{ownedVar("xs", array), ownedVar("xs", array)}
		flow = callbackStageFlow()
		if err := validateOwnershipValue(e, &flow, fs); err != nil {
			t.Fatal("self comparison cannot consume or exclusively borrow", op, err)
		}
		fs["editRight"] = Function{Symbol: "editRight", Result: array, Parameters: []Value{{Name: "xs", Type: array, Ownership: OwnershipBorrowMut}}}
		e.Arguments[1] = ownedCall("editRight", array, e.Arguments[0])
		flow = callbackStageFlow()
		if err := validateOwnershipValue(e, &flow, fs); err == nil {
			t.Fatal("held first array mutated while preparing second", op)
		}
	}
}
