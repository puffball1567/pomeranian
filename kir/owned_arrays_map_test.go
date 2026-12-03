package kir

import "testing"

func ownedArrayMapModule(op string, indexed, dynamic bool) Module {
	m := ownedArrayModule()
	params := []Type{TypeI64}
	values := []Value{{Name: "v", Type: TypeI64}}
	if indexed {
		params = append(params, TypeI64)
		values = append(values, Value{Name: "i", Type: TypeI64})
	}
	result := TypeI64
	body := ownedVar("v", TypeI64)
	if op == "dynamic-box-flat-map" {
		result = ArrayType(2, TypeI64)
		kind := "array-new"
		if dynamic {
			result = DynamicArrayType(TypeI64)
			kind = "dynamic-new"
		}
		last := ownedVar("v", TypeI64)
		if indexed {
			last = ownedVar("i", TypeI64)
		}
		body = Expression{Op: kind, Type: result, Arguments: []Expression{ownedVar("v", TypeI64), last}}
	}
	cb := Function{Name: "MapValue", Symbol: "owner_map_value", Parameters: values, Result: result, Body: []Statement{ownedReturn(body)}}
	m.Functions = append(m.Functions, cb)
	f := &m.Functions[3]
	f.Result = DynamicArrayType(TypeI64)
	f.Body = []Statement{ownedReturn(Expression{Op: op, Type: f.Result, Arguments: []Expression{ownedVar("xs", f.Parameters[0].Type), {Op: "function-ref", Target: cb.Symbol, Type: FunctionType(params, result)}}})}
	return m
}

func TestOwnedArrayMapContracts(t *testing.T) {
	for _, op := range []string{"dynamic-box-map", "dynamic-box-flat-map"} {
		for _, indexed := range []bool{false, true} {
			for _, dynamic := range []bool{false, true} {
				m := ownedArrayMapModule(op, indexed, dynamic)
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
					t.Fatal("mapping must borrow read-only", op)
				}
				if !foreignStatefulFunctions(map[string]Function{f.Symbol: f})[f.Symbol] {
					t.Fatal("callback effects lost", op)
				}
				for _, edit := range []func(*Expression){
					func(e *Expression) { e.Arguments = nil }, func(e *Expression) { e.Type = TypeI64 },
					func(e *Expression) { e.Target = "unrelated" }, func(e *Expression) { e.TypeArguments = []Type{TypeI64} },
					func(e *Expression) { e.Arguments[1] = ownedVar("nullable", e.Arguments[1].Type) },
					func(e *Expression) { e.Arguments[1].Type = FunctionType([]Type{TypeBool}, TypeI64) },
					func(e *Expression) { e.Arguments[1].Type = FunctionType([]Type{TypeI64, TypeU64}, TypeI64) },
					func(e *Expression) { e.Arguments[1].Type = FunctionType([]Type{TypeI64}, TypeVoid) },
				} {
					e := *f.Body[0].Value
					e.Arguments = append([]Expression(nil), e.Arguments...)
					edit(&e)
					if err := validateOwnedArrayAccess(e); err == nil {
						t.Fatal("malformed map accepted", op, e)
					}
				}
			}
		}
	}
}

func TestOwnedArrayMapValueConstraints(t *testing.T) {
	for _, op := range []string{"dynamic-box-map", "dynamic-box-flat-map"} {
		e := *ownedArrayMapModule(op, false, false).Functions[3].Body[0].Value
		for _, typ := range []Type{TypeBool, TypeF32, TypeString, ArrayType(2, TypeI64), DynamicArrayType(TypeString), RecordType([]RecordField{{Name: "value", Type: TypeString}}), OwnedScalarType(TypeI64), ScalarRefType(TypeI64), SharedBoxType(TypeI64)} {
			result := typ
			if op == "dynamic-box-flat-map" {
				result = ArrayType(2, typ)
			}
			e.Type = DynamicArrayType(typ)
			e.Arguments[1].Type = FunctionType([]Type{TypeI64}, result)
			if err := validateOwnedArrayAccess(e); (err == nil) != scalarLoopValueType(Function{}, typ) {
				t.Fatal(op, typ, err)
			}
		}
		param := ParameterType("T")
		e.Type = DynamicArrayType(param)
		result := param
		if op == "dynamic-box-flat-map" {
			result = ArrayType(2, param)
		}
		e.Arguments[1].Type = FunctionType([]Type{TypeI64}, result)
		for _, constraint := range []string{"integer", "comparable", "number", "any"} {
			f := Function{TypeParameters: []TypeParameter{{Name: "T", Constraint: constraint}}}
			if err := validateOwnedArrayAccessForFunction(f, e); (err == nil) != (constraint != "any") {
				t.Fatal(op, constraint, err)
			}
		}
	}
}
