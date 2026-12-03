package kir

import "testing"

func TestOwnedArrayCoreOperandStaging(t *testing.T) {
	a := DynamicArrayType(OwnedScalarType(TypeI64))
	box := OwnedScalarType(TypeI64)
	xs := ownedVar("xs", a)
	c := ownedVar("c", box)
	fs := callbackStageFunctions()
	fs["peek"] = Function{Symbol: "peek", Result: TypeI64, Parameters: []Value{{Name: "xs", Type: a, Ownership: OwnershipBorrow}}}
	fs["incoming"] = Function{Symbol: "incoming", Result: box, Parameters: []Value{{Name: "c", Type: box, Ownership: OwnershipBorrowMut}}}
	e := Expression{Op: "dynamic-box-write", Type: TypeBool, Arguments: []Expression{ownedCall("make", a, c), ownedCall("context", TypeI64, c), ownedRead(c)}}
	f := callbackStageFlow()
	if err := validateOwnershipValue(e, &f, fs); err != nil {
		t.Fatal("completed factory stages", err)
	}
	makeFn := fs["make"]
	makeFn.Parameters[0].Ownership = OwnershipConsume
	fs["make"] = makeFn
	f = callbackStageFlow()
	if err := validateOwnershipValue(e, &f, fs); err == nil {
		t.Fatal("receiver consumed owner before endpoint read")
	}
	fs = callbackStageFunctions()
	fs["peek"] = Function{Symbol: "peek", Result: TypeI64, Parameters: []Value{{Name: "xs", Type: a, Ownership: OwnershipBorrow}}}
	e = Expression{Op: "dynamic-box-write", Type: TypeBool, Arguments: []Expression{xs, ownedCall("peek", TypeI64, xs), ownedCall("peek", TypeI64, xs)}}
	f = callbackStageFlow()
	if err := validateOwnershipValue(e, &f, fs); err != nil {
		t.Fatal("scalar snapshots of held input", err)
	}
	e.Arguments[1] = ownedCall("edit", TypeI64, xs)
	f = callbackStageFlow()
	if err := validateOwnershipValue(e, &f, fs); err == nil {
		t.Fatal("held receiver mutation accepted")
	}
	for _, op := range []string{"dynamic-box-write", "dynamic-box-replace", "dynamic-box-push", "dynamic-box-insert", "dynamic-box-pop", "dynamic-box-shift", "dynamic-box-remove", "dynamic-box-reserve", "dynamic-box-swap", "dynamic-box-move", "dynamic-box-clear", "dynamic-box-truncate"} {
		e := Expression{Op: op, Type: TypeBool, Arguments: []Expression{xs}}
		index := Expression{Op: "constant", Type: TypeI64, Value: "0"}
		payload := Expression{Op: "constant", Type: TypeI64, Value: "7"}
		owner := Expression{Op: "owned-new", Type: box, Arguments: []Expression{payload}}
		switch op {
		case "dynamic-box-write":
			e.Arguments = append(e.Arguments, index, payload)
		case "dynamic-box-replace", "dynamic-box-insert":
			e.Arguments = append(e.Arguments, index, owner)
		case "dynamic-box-push":
			e.Arguments = append(e.Arguments, owner)
		case "dynamic-box-pop", "dynamic-box-shift":
			e.Type = dynamicArrayResult(TypeI64)
		case "dynamic-box-remove":
			e.Type = dynamicArrayResult(TypeI64)
			e.Arguments = append(e.Arguments, index)
		case "dynamic-box-reserve", "dynamic-box-truncate":
			e.Arguments = append(e.Arguments, index)
		case "dynamic-box-swap", "dynamic-box-move":
			e.Arguments = append(e.Arguments, index, index)
		case "dynamic-box-clear":
			e.Type = TypeI64
		}
		if err := validateOwnedArrayAccess(e); err != nil {
			t.Fatal("invalid flow fixture", op, err)
		}
		f = callbackStageFlow()
		f.references["saved"] = referenceOrigins{"xs"}
		if err := validateOwnedArrayCoreFlow(e, &f, fs); err == nil {
			t.Fatal("live receiver view accepted", op)
		}
		f = callbackStageFlow()
		f.readOnly["xs"] = true
		if err := validateOwnedArrayCoreFlow(e, &f, fs); err == nil {
			t.Fatal("const receiver accepted", op)
		}
	}
}
