package kir

import "testing"

func ownedArrayFindModule(op string, indexed bool) Module {
	m := ownedArrayCallbackModule("dynamic-box-count-if", indexed)
	f := &m.Functions[3]
	e := f.Body[0].Value
	e.Op = op
	f.Result = dynamicArrayResult(TypeI64)
	if ownedArrayFindFallback(op) {
		f.Result = TypeI64
		e.Arguments = append(e.Arguments, Expression{Op: "constant", Type: TypeI64, Value: "-7"})
	}
	e.Type = f.Result
	return m
}

func TestOwnedArrayFindContracts(t *testing.T) {
	for _, op := range []string{"dynamic-box-find", "dynamic-box-find-last", "dynamic-box-find-or", "dynamic-box-find-last-or"} {
		for _, indexed := range []bool{false, true} {
			m := ownedArrayFindModule(op, indexed)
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
			if f.Parameters[0].Ownership != OwnershipBorrow {
				t.Fatal("find did not infer read-only borrow", op)
			}
			if !foreignStatefulFunctions(map[string]Function{f.Symbol: f})[f.Symbol] {
				t.Fatal("predicate effects lost", op)
			}
			for _, edit := range []func(*Expression){
				func(e *Expression) { e.Arguments = nil }, func(e *Expression) { e.Type = TypeString },
				func(e *Expression) { e.Target = "unrelated" }, func(e *Expression) { e.TypeArguments = []Type{TypeI64} },
				func(e *Expression) { e.Arguments[1] = ownedVar("nullable", e.Arguments[1].Type) },
				func(e *Expression) { e.Arguments[1].Type = FunctionType([]Type{TypeI64}, TypeI64) },
				func(e *Expression) { e.Arguments[1].Type = FunctionType([]Type{TypeBool}, TypeBool) },
				func(e *Expression) { e.Arguments[1].Type = FunctionType([]Type{TypeI64, TypeU64}, TypeBool) },
				func(e *Expression) {
					owner := OwnedScalarType(TypeI64)
					e.Arguments = append(e.Arguments, ownedVar("owner", owner))
					e.Arguments[1].Type = FunctionType([]Type{owner, TypeI64}, TypeBool)
				},
			} {
				e := *f.Body[0].Value
				e.Arguments = append([]Expression(nil), e.Arguments...)
				edit(&e)
				if err := validateOwnedArrayAccess(e); err == nil {
					t.Fatal("malformed find accepted", op, e)
				}
			}
			if ownedArrayFindFallback(op) {
				e := *f.Body[0].Value
				e.Arguments = append([]Expression(nil), e.Arguments...)
				e.Arguments[2].Type = TypeU64
				if err := validateOwnedArrayAccess(e); err == nil {
					t.Fatal("wrong fallback accepted", op)
				}
				e.Arguments = e.Arguments[:2]
				if err := validateOwnedArrayAccess(e); err == nil {
					t.Fatal("missing fallback accepted", op)
				}
			}
		}
	}
}

func TestOwnedArrayFindFallbackOwnershipOrder(t *testing.T) {
	box := OwnedScalarType(TypeI64)
	c := ownedVar("c", box)
	for _, op := range []string{"dynamic-box-find-or", "dynamic-box-find-last-or", "array-findOr", "array-findLastOr"} {
		array := DynamicArrayType(box)
		if op == "array-findOr" || op == "array-findLastOr" {
			array = DynamicArrayType(TypeI64)
		}
		e := Expression{Op: op, Type: TypeI64, Arguments: []Expression{
			ownedVar("xs", array), {Op: "function-ref", Target: "predicate", Type: FunctionType([]Type{TypeI64, TypeI64}, TypeBool)},
			ownedRead(c), ownedCall("consume", TypeI64, c),
		}}
		flow := callbackStageFlow()
		if err := validateOwnershipValue(e, &flow, callbackStageFunctions()); err == nil {
			t.Fatal("fallback used owner consumed by capture", op)
		}
		e.Arguments[2], e.Arguments[3] = e.Arguments[3], e.Arguments[2]
		flow = callbackStageFlow()
		if err := validateOwnershipValue(e, &flow, callbackStageFunctions()); err != nil {
			t.Fatal("capture must finish before eager fallback", op, err)
		}
	}
}

func TestOwnedArrayFindCaptureConstraints(t *testing.T) {
	for _, op := range []string{"dynamic-box-find", "dynamic-box-find-last", "dynamic-box-find-or", "dynamic-box-find-last-or"} {
		e := *ownedArrayFindModule(op, false).Functions[3].Body[0].Value
		e.Arguments = append(e.Arguments, ownedVar("capture", ParameterType("T")))
		e.Arguments[1].Type = FunctionType([]Type{ParameterType("T"), TypeI64}, TypeBool)
		for _, constraint := range []string{"integer", "comparable", "number", "any"} {
			f := Function{TypeParameters: []TypeParameter{{Name: "T", Constraint: constraint}}}
			err := validateOwnedArrayAccessForFunction(f, e)
			if (err == nil) != (constraint != "any") {
				t.Fatal(op, constraint, "wrong generic capture proof", err)
			}
		}
		if err := validateOwnedArrayAccess(e); err == nil {
			t.Fatal("undeclared generic capture admitted", op)
		}
		for _, typ := range []Type{OwnedScalarType(TypeI64), ScalarRefType(TypeI64), DynamicArrayType(OwnedScalarType(TypeI64)), RecordType([]RecordField{{Name: "borrow", Type: ScalarRefType(TypeI64)}})} {
			e.Arguments[len(e.Arguments)-1].Type = typ
			e.Arguments[1].Type = FunctionType([]Type{typ, TypeI64}, TypeBool)
			if err := validateOwnedArrayAccess(e); err == nil {
				t.Fatal("owner/reference capture admitted", op, typ)
			}
		}
	}
}
