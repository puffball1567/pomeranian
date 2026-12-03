package kir

import "testing"

func ownedArrayTransferModule(op string) Module {
	m := ownedArrayModule()
	f := &m.Functions[3]
	array := f.Parameters[0].Type
	f.Parameters = []Value{{Name: "a", Type: array}, {Name: "b", Type: array}}
	e := Expression{Op: op, Type: TypeBool, Arguments: []Expression{ownedVar("a", array), ownedVar("b", array)}}
	if op != "dynamic-box-transfer-all" {
		f.Parameters = append(f.Parameters, Value{Name: "i", Type: TypeI64})
		e.Arguments = append(e.Arguments, ownedVar("i", TypeI64))
	}
	if op == "dynamic-box-exchange" || op == "dynamic-box-transfer-range" {
		f.Parameters = append(f.Parameters, Value{Name: "j", Type: TypeU64})
		e.Arguments = append(e.Arguments, ownedVar("j", TypeU64))
	}
	f.Result, f.Body = TypeBool, []Statement{ownedReturn(e)}
	return m
}

func TestOwnedArrayTransferContracts(t *testing.T) {
	for _, op := range []string{"dynamic-box-transfer", "dynamic-box-transfer-all", "dynamic-box-exchange", "dynamic-box-transfer-range"} {
		t.Run(op, func(t *testing.T) {
			m := ownedArrayTransferModule(op)
			data, _, err := Encode(m)
			if err != nil {
				t.Fatal(err)
			}
			decoded, err := Decode(data)
			if err != nil {
				t.Fatal(err)
			}
			if _, err := EmitCPP(decoded); err != nil {
				t.Fatal(err)
			}
			f := InferOwnership(m).Functions[3]
			for i := 0; i < 2; i++ {
				if f.Parameters[i].Ownership != OwnershipBorrowMut {
					t.Fatal("receiver not mutably borrowed", i, f.Parameters[i])
				}
				functions := map[string]Function{f.Symbol: f}
				if !expressionMutatesOwner(*f.Body[0].Value, f.Parameters[i].Name, functions) {
					t.Fatal("receiver mutation omitted", i)
				}
				bad := ownedArrayTransferModule(op)
				bad.Functions[3].Parameters[i].Ownership = OwnershipBorrow
				if err := Validate(bad); err == nil {
					t.Fatal("read-only receiver accepted", i)
				}
			}
			e := *f.Body[0].Value
			functions := map[string]Function{f.Symbol: f}
			if cppReadOnlyOperand(e) || !foreignStatefulFunctions(functions)[f.Symbol] {
				t.Fatal("transfer mutation omitted from effects")
			}
			for _, edit := range []func(*Expression){
				func(e *Expression) { e.Target = "unrelated" },
				func(e *Expression) { e.Arguments = nil },
				func(e *Expression) { e.Type = TypeI64 },
				func(e *Expression) { e.Arguments[1].Type = DynamicArrayType(OwnedScalarType(TypeBool)) },
			} {
				bad := e
				bad.Arguments = append([]Expression(nil), e.Arguments...)
				edit(&bad)
				if err := validateOwnedArrayAccess(bad); err == nil {
					t.Fatal("malformed transfer accepted", bad)
				}
			}
		})
	}
}

func TestOwnedArrayTransferLocalAliasContract(t *testing.T) {
	for _, op := range []string{"dynamic-box-transfer", "dynamic-box-transfer-all", "dynamic-box-exchange", "dynamic-box-transfer-range"} {
		m := ownedArrayTransferModule(op)
		e := *m.Functions[3].Body[0].Value
		array := e.Arguments[0].Type
		e.Arguments = append([]Expression(nil), e.Arguments...)
		e.Arguments[0], e.Arguments[1] = ownedVar("items", array), ownedVar("items", array)
		for i := 2; i < len(e.Arguments); i++ {
			e.Arguments[i] = Expression{Op: "constant", Type: e.Arguments[i].Type, Value: "0"}
		}
		f := &m.Functions[5]
		f.Body = append(f.Body[:2], ownedDiscard(e), f.Body[2])
		if err := Validate(m); err != nil {
			t.Fatal("checked intrinsic same-array contract rejected", op, err)
		}
		// Read-only and observed roots stay protected despite the local alias rule.
		m.Functions[5].Body[1].ReadOnly = true
		if err := Validate(m); err == nil {
			t.Fatal("same-array contract bypassed const", op)
		}
		flow := ownershipFlow{references: map[string]referenceOrigins{"observer": {"items"}}}
		visit := func(Expression, OwnershipMode, map[string]OwnershipMode) error { return nil }
		merge := func(m map[string]OwnershipMode, n string, mode OwnershipMode) error { m[n] = mode; return nil }
		if _, err := ownedArrayTransferUses(e, &flow, visit, merge); err == nil {
			t.Fatal("same-array contract bypassed an outstanding observation", op)
		}
	}
}

func TestOwnedArrayStorageContracts(t *testing.T) {
	for _, op := range []string{"dynamic-box-reserve", "dynamic-box-capacity"} {
		m := ownedArrayModule()
		f := &m.Functions[3]
		e := Expression{Op: op, Type: TypeI64, Arguments: []Expression{ownedVar("xs", f.Parameters[0].Type)}}
		want := OwnershipBorrow
		if op == "dynamic-box-reserve" {
			e.Type, want = TypeBool, OwnershipBorrowMut
			e.Arguments = append(e.Arguments, Expression{Op: "constant", Type: TypeU64, Value: "18446744073709551615"})
		}
		f.Result, f.Body = e.Type, []Statement{ownedReturn(e)}
		if _, err := EmitCPP(m); err != nil {
			t.Fatal(op, err)
		}
		if mode := InferOwnership(m).Functions[3].Parameters[0].Ownership; mode != want {
			t.Fatal(op, mode, want)
		}
		bad := e
		bad.Target = "unrelated"
		if err := validateOwnedArrayAccess(bad); err == nil {
			t.Fatal("storage metadata bypassed", op)
		}
	}
}
