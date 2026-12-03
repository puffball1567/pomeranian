package kir

import "testing"

func ownedArrayFoldModule(op string, indexed bool) Module {
	m := ownedArrayModule()
	cb := Function{Name: "FoldStep", Symbol: "owner_fold_step", Parameters: []Value{{Name: "a", Type: TypeI64}, {Name: "v", Type: TypeI64}}, Result: TypeI64}
	params := []Type{TypeI64, TypeI64}
	if indexed {
		cb.Parameters = append(cb.Parameters, Value{Name: "i", Type: TypeI64})
		params = append(params, TypeI64)
	}
	// Decimal accumulation makes direction observable without depending on overflow.
	cb.Body = []Statement{ownedReturn(Expression{Op: "binary", Type: TypeI64, Operator: "+", Arguments: []Expression{{Op: "binary", Type: TypeI64, Operator: "*", Arguments: []Expression{ownedVar("a", TypeI64), {Op: "constant", Type: TypeI64, Value: "10"}}}, ownedVar("v", TypeI64)}})}
	m.Functions = append(m.Functions, cb)
	f := &m.Functions[3]
	e := Expression{Op: op, Type: TypeI64, Arguments: []Expression{ownedVar("xs", f.Parameters[0].Type), {Op: "function-ref", Type: FunctionType(params, TypeI64), Target: cb.Symbol}, {Op: "constant", Type: TypeI64, Value: "7"}}}
	f.Result, f.Body = TypeI64, []Statement{ownedReturn(e)}
	return m
}

func TestOwnedArrayFoldContracts(t *testing.T) {
	for _, op := range []string{"dynamic-box-reduce", "dynamic-box-reduce-right"} {
		for _, indexed := range []bool{false, true} {
			m := ownedArrayFoldModule(op, indexed)
			data, _, err := Encode(m)
			if err != nil {
				t.Fatal(err)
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
				t.Fatal("fold must infer read-only borrowing", op, f.Parameters)
			}
			if !foreignStatefulFunctions(map[string]Function{f.Symbol: f})[f.Symbol] {
				t.Fatal("callback effect lost", op)
			}
			for _, edit := range []func(*Expression){
				func(e *Expression) { e.Arguments = e.Arguments[:2] }, func(e *Expression) { e.Type = TypeBool },
				func(e *Expression) { e.Target = "unrelated" }, func(e *Expression) { e.TypeArguments = []Type{TypeI64} },
				func(e *Expression) { e.Arguments[1] = ownedVar("nullable", e.Arguments[1].Type) },
				func(e *Expression) { e.Arguments[1].Type = FunctionType([]Type{TypeI64, TypeBool}, TypeI64) },
				func(e *Expression) { e.Arguments[1].Type = FunctionType([]Type{TypeI64, TypeI64, TypeU64}, TypeI64) },
				func(e *Expression) { e.Arguments[1].Type = FunctionType([]Type{TypeI64, TypeI64}, TypeBool) },
				func(e *Expression) {
					e.Arguments[2].Type = OwnedScalarType(TypeI64)
					e.Type = e.Arguments[2].Type
					e.Arguments[1].Type = FunctionType([]Type{e.Type, TypeI64}, e.Type)
				},
			} {
				e := *f.Body[0].Value
				e.Arguments = append([]Expression(nil), e.Arguments...)
				edit(&e)
				if err := validateOwnedArrayAccess(e); err == nil {
					t.Fatal("malformed fold accepted", op, e)
				}
			}
		}
	}
}

func TestOwnedArrayFoldAccumulatorConstraints(t *testing.T) {
	e := *ownedArrayFoldModule("dynamic-box-reduce", false).Functions[3].Body[0].Value
	for _, typ := range []Type{TypeI8, TypeU64, TypeBool, TypeF32, TypeF64, TypeString, ArrayType(2, TypeI64), DynamicArrayType(TypeString), RecordType([]RecordField{{Name: "value", Type: TypeI64}})} {
		e.Type = typ
		e.Arguments[2].Type = typ
		e.Arguments[1].Type = FunctionType([]Type{typ, TypeI64}, typ)
		if err := validateOwnedArrayAccess(e); err != nil {
			t.Fatal(typ, err)
		}
	}
	p := ParameterType("T")
	e.Type = p
	e.Arguments[2].Type = p
	e.Arguments[1].Type = FunctionType([]Type{p, TypeI64}, p)
	for _, constraint := range []string{"integer", "number", "comparable", "any"} {
		f := Function{TypeParameters: []TypeParameter{{Name: "T", Constraint: constraint}}}
		if err := validateOwnedArrayAccessForFunction(f, e); (err == nil) != (constraint != "any") {
			t.Fatal(constraint, err)
		}
	}
}
