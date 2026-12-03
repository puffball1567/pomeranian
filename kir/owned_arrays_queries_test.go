package kir

import "testing"

func ownedArrayQueryModule(op string, indexed bool) Module {
	m := ownedArrayCallbackModule("dynamic-box-count-if", indexed)
	f := &m.Functions[3]
	f.Result = ownedArrayQueryResult(op)
	f.Body[0].Value.Op, f.Body[0].Value.Type = op, f.Result
	return m
}

func TestOwnedArrayQueryContracts(t *testing.T) {
	for _, op := range []string{"dynamic-box-find-index", "dynamic-box-find-last-index", "dynamic-box-some", "dynamic-box-every"} {
		for _, indexed := range []bool{false, true} {
			m := ownedArrayQueryModule(op, indexed)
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
			f := InferOwnership(m).Functions[3]
			if f.Parameters[0].Ownership != OwnershipBorrow {
				t.Fatal("query must infer read-only borrow", op, f.Parameters)
			}
			if !foreignStatefulFunctions(map[string]Function{f.Symbol: f})[f.Symbol] {
				t.Fatal("predicate effects lost", op)
			}
			for _, edit := range []func(*Expression){
				func(e *Expression) { e.Arguments = nil },
				func(e *Expression) { e.Type = TypeU64 },
				func(e *Expression) { e.Target = "unrelated" },
				func(e *Expression) { e.TypeArguments = []Type{TypeI64} },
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
					t.Fatal("malformed query accepted", op, e)
				}
			}
		}
	}
}
