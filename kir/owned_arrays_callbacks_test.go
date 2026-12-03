package kir

import "testing"

func ownedArrayCallbackModule(op string, indexed bool) Module {
	m := ownedArrayModule()
	result := TypeBool
	if op == "dynamic-box-transform" {
		result = TypeI64
	}
	callback := Function{Name: "Callback", Symbol: "owner_callback", Parameters: []Value{{Name: "v", Type: TypeI64}}, Result: result}
	value := ownedVar("v", TypeI64)
	if result == TypeBool {
		value = Expression{Op: "constant", Type: TypeBool, Value: "true"}
	}
	params := []Type{TypeI64}
	if indexed {
		callback.Parameters = append(callback.Parameters, Value{Name: "i", Type: TypeI64})
		params = append(params, TypeI64)
	}
	callback.Body = []Statement{ownedReturn(value)}
	m.Functions = append(m.Functions, callback)
	f := &m.Functions[3]
	e := Expression{Op: op, Type: TypeI64, Arguments: []Expression{ownedVar("xs", f.Parameters[0].Type), {Op: "function-ref", Target: callback.Symbol, Type: FunctionType(params, result)}}}
	f.Result, f.Body = TypeI64, []Statement{ownedReturn(e)}
	return m
}

func TestOwnedArrayCallbackContracts(t *testing.T) {
	for _, op := range []string{"dynamic-box-transform", "dynamic-box-retain", "dynamic-box-count-if"} {
		for _, indexed := range []bool{false, true} {
			m := ownedArrayCallbackModule(op, indexed)
			data, _, err := Encode(m)
			if err != nil {
				t.Fatal(op, err)
			}
			decoded, err := Decode(data)
			if err != nil {
				t.Fatal(err)
			}
			if _, err := EmitCPP(decoded); err != nil {
				t.Fatal(op, err)
			}
			mode := OwnershipBorrowMut
			if op == "dynamic-box-count-if" {
				mode = OwnershipBorrow
			}
			f := InferOwnership(m).Functions[3]
			if f.Parameters[0].Ownership != mode {
				t.Fatal(op, "wrong receiver mode", f.Parameters)
			}
			if !foreignStatefulFunctions(map[string]Function{f.Symbol: f})[f.Symbol] {
				t.Fatal("callback effects lost", op)
			}
			for _, edit := range []func(*Expression){
				func(e *Expression) { e.Arguments = nil }, func(e *Expression) { e.Type = TypeBool },
				func(e *Expression) { e.Target = "unrelated" }, func(e *Expression) { e.TypeArguments = []Type{TypeI64} },
				func(e *Expression) {
					e.Arguments[1].Op = "variable"
					e.Arguments[1].Target = ""
					e.Arguments[1].Name = "possibly_null"
				},
				func(e *Expression) { e.Arguments[1].Type = FunctionType([]Type{TypeBool}, TypeI64) },
				func(e *Expression) {
					e.Arguments = append(e.Arguments, ownedVar("hidden_owner", OwnedScalarType(TypeI64)))
				},
			} {
				e := *f.Body[0].Value
				e.Arguments = append([]Expression(nil), e.Arguments...)
				edit(&e)
				if err := validateOwnedArrayAccess(e); err == nil {
					t.Fatal("malformed callback accepted", op, e)
				}
			}
		}
	}
}

func TestOwnedArrayCallbackCaptureConstraints(t *testing.T) {
	m := ownedArrayCallbackModule("dynamic-box-retain", false)
	e := *m.Functions[3].Body[0].Value
	e.Arguments = append([]Expression(nil), e.Arguments...)
	p := ParameterType("T")
	e.Arguments[1].Type = FunctionType([]Type{p, TypeI64}, TypeBool)
	e.Arguments = append(e.Arguments, ownedVar("capture", p))
	for _, constraint := range []string{"integer", "comparable", "number", "any"} {
		f := Function{TypeParameters: []TypeParameter{{Name: "T", Constraint: constraint}}}
		err := validateOwnedArrayAccessForFunction(f, e)
		if (err == nil) != (constraint != "any") {
			t.Fatal("capture proof mismatch", constraint, err)
		}
	}
	if err := validateOwnedArrayAccess(e); err == nil {
		t.Fatal("undeclared capture type parameter accepted")
	}
	for _, typ := range []Type{OwnedScalarType(TypeI64), ScalarRefType(TypeI64), SharedBoxType(TypeI64), DynamicArrayType(OwnedScalarType(TypeI64))} {
		e.Arguments[1].Type = FunctionType([]Type{typ, TypeI64}, TypeBool)
		e.Arguments[2].Type = typ
		if err := validateOwnedArrayAccess(e); err == nil {
			t.Fatal("capability capture admitted", typ)
		}
	}
}
