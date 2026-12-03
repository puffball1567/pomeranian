package kir

import (
	"strings"
	"testing"
)

func smallOwnedModule() Module {
	owner := OwnedScalarType(TypeU32)
	p := ownedVar("p", owner)
	x := ownedVar("x", owner)
	one := Expression{Op: "constant", Type: TypeU32, Value: "1"}
	return Module{Version: Version, Memory: MemoryHosted, Name: "checked_owner", Entry: "kir_result", Functions: []Function{
		{Name: "Peek", Symbol: "peek", Parameters: []Value{{Name: "p", Type: owner}}, Result: TypeU32, Body: []Statement{ownedReturn(ownedRead(p))}},
		{Name: "Give", Symbol: "give", Parameters: []Value{{Name: "p", Type: owner}}, Result: owner, Body: []Statement{ownedReturn(p)}},
		{Name: "Drain", Symbol: "drain", Parameters: []Value{{Name: "p", Type: owner}}, Result: TypeU32,
			Body: []Statement{ownedDeclare("taken", p), ownedReturn(ownedRead(ownedVar("taken", owner)))}},
		{Name: "Result", Symbol: "kir_result", ExportC: true, Result: TypeU32,
			Body: []Statement{ownedDeclare("x", ownedNew(one)), ownedReturn(ownedRead(x))}},
	}}
}

func TestOwnedScalarRejectsUnsafePrograms(t *testing.T) {
	owner := OwnedScalarType(TypeU32)
	x := ownedVar("x", owner)
	one := Expression{Op: "constant", Type: TypeU32, Value: "1"}
	tests := []struct {
		name string
		edit func(*Module)
		want string
	}{
		{"heap without policy", func(m *Module) { m.Memory = "" }, "requires memory policy hosted"},
		{"unknown allocator", func(m *Module) { m.Memory = "fixed-arena" }, "memory policy"},
		{"uninitialized owner", func(m *Module) { m.Functions[3].Body[0].Value = nil }, "requires initialization"},
		{"copy parameter", func(m *Module) { m.Functions[0].Parameters[0].Ownership = OwnershipValue }, "requires borrow or consume"},
		{"return borrowed owner", func(m *Module) { m.Functions[1].Parameters[0].Ownership = OwnershipBorrow }, "cannot be consumed"},
		{"store borrowed owner", func(m *Module) { m.Functions[2].Parameters[0].Ownership = OwnershipBorrow }, "cannot be consumed"},
		{"export owner result", func(m *Module) { m.Functions[1].ExportC = true }, "cannot export an owned scalar"},
		{"export owner argument", func(m *Module) { m.Functions[0].ExportC = true }, "C ABI parameter"},
		{"wrong payload", func(m *Module) {
			m.Functions[3].Body[0].Value.Arguments[0] = Expression{Op: "constant", Type: TypeBool, Value: "true"}
		}, "matching scalar payload"},
		{"wrong read type", func(m *Module) { m.Functions[3].Body[1].Value.Type = TypeI32 }, "must match scalar payload"},
		{"no read operand", func(m *Module) { m.Functions[3].Body[1].Value.Arguments = nil }, "requires one owner"},
		{"scalar read operand", func(m *Module) { m.Functions[3].Body[1].Value.Arguments = []Expression{one} }, "must match scalar payload"},
		{"constant overflow", func(m *Module) {
			m.Functions[3].Body[0].Value = ptrExpression(ownedNew(Expression{Op: "constant", Type: TypeU8, Value: "256"}))
		}, "outside u8"},
		{"nested owner", func(m *Module) { m.Functions[3].Body[0].Type = OwnedScalarType(owner) }, "invalid declaration"},
		{"self move assignment", func(m *Module) {
			m.Functions[3].Body = append(m.Functions[3].Body[:1], ownedAssign("x", x), ownedReturn(ownedRead(x)))
		}, "using itself"},
		{"use after declaration move", func(m *Module) {
			m.Functions[3].Body = append(m.Functions[3].Body[:1], ownedDeclare("y", x), ownedReturn(ownedRead(x)))
		}, "used after consume"},
		{"use after call move", func(m *Module) {
			m.Functions[3].Body = append(m.Functions[3].Body[:1], ownedDeclare("y", ownedCall("give", owner, x)), ownedReturn(ownedRead(x)))
		}, "used after consume"},
		{"branch consumes", func(m *Module) {
			cond := Expression{Op: "constant", Type: TypeBool, Value: "false"}
			m.Functions[3].Body = append(m.Functions[3].Body[:1], Statement{Op: "if", Condition: &cond, Then: []Statement{ownedDeclare("taken", x)}}, ownedReturn(ownedRead(x)))
		}, "used after consume"},
		{"owned comparison", func(m *Module) {
			m.Functions[3].Result = TypeBool
			m.Functions[3].Body[1] = ownedReturn(Expression{Op: "binary", Type: TypeBool, Operator: "==", Arguments: []Expression{x, x}})
		}, "binary == is invalid"},
		{"hidden variable effects", func(m *Module) {
			m.Functions[3].Body[1].Value.Arguments[0].Arguments = []Expression{ownedCall("give", owner, x)}
		}, "variable expression cannot contain arguments"},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			m := smallOwnedModule()
			test.edit(&m)
			if err := Validate(m); err == nil || !strings.Contains(err.Error(), test.want) {
				t.Fatalf("error=%v, want %q", err, test.want)
			}
			if _, err := EmitGo(m, "generated"); err == nil {
				t.Fatal("Go emitter bypassed rejection")
			}
			if _, err := EmitCPP(m); err == nil {
				t.Fatal("C++ emitter bypassed rejection")
			}
		})
	}
}

func TestOwnedScalarRejectsNestedBorrowConsumeInEitherOrder(t *testing.T) {
	owner := OwnedScalarType(TypeU32)
	x := ownedVar("x", owner)
	for _, reverse := range []bool{false, true} {
		m := smallOwnedModule()
		args := []Expression{ownedCall("peek", TypeU32, x), ownedCall("drain", TypeU32, x)}
		if reverse {
			args[0], args[1] = args[1], args[0]
		}
		m.Functions[3].Body[1] = ownedReturn(Expression{Op: "binary", Type: TypeU32, Operator: "+", Arguments: args})
		if err := Validate(m); err == nil || !strings.Contains(err.Error(), "incompatible within one expression") {
			t.Fatalf("reverse=%v: %v", reverse, err)
		}
	}
}

func TestOwnedScalarRejectsUncheckedGenericInstantiation(t *testing.T) {
	m := smallOwnedModule()
	typ := ParameterType("T")
	m.Functions = append(m.Functions, Function{Name: "Identity", Symbol: "identity", TypeParameters: []TypeParameter{{Name: "T", Constraint: "any"}},
		Parameters: []Value{{Name: "p", Type: typ}}, Result: typ, Body: []Statement{ownedReturn(ownedVar("p", typ))}})
	call := ownedCall("identity", OwnedScalarType(TypeU32), ownedVar("x", OwnedScalarType(TypeU32)))
	call.TypeArguments = []Type{OwnedScalarType(TypeU32)}
	m.Functions[3].Body[1] = ownedReturn(ownedRead(call))
	if err := Validate(m); err == nil || !strings.Contains(err.Error(), "generic specialization") {
		t.Fatalf("error=%v", err)
	}
}

func TestOwnershipInferenceRecursiveFixedPoint(t *testing.T) {
	// Every node reaches a consuming function, including a cycle. Changing
	// declaration order must not cache a provisional borrowed result.
	for _, reverse := range []bool{false, true} {
		m := smallOwnedModule()
		owner := OwnedScalarType(TypeU32)
		p := ownedVar("p", owner)
		zero := Expression{Op: "constant", Type: TypeU32, Value: "0"}
		for _, edge := range [][2]string{{"cycle_a", "cycle_b"}, {"cycle_b", "cycle_a"}, {"caller", "cycle_b"}} {
			body := []Statement{ownedDeclare("ignored", ownedCall(edge[1], TypeU32, p)), ownedReturn(zero)}
			if edge[0] == "cycle_a" {
				body = append(body[:1], ownedDeclare("taken", p), ownedReturn(zero))
			}
			m.Functions = append(m.Functions, Function{Name: edge[0], Symbol: edge[0], Parameters: []Value{{Name: "p", Type: owner}}, Result: TypeU32, Body: body})
		}
		if reverse {
			for i, j := 0, len(m.Functions)-1; i < j; i, j = i+1, j-1 {
				m.Functions[i], m.Functions[j] = m.Functions[j], m.Functions[i]
			}
		}
		resolved := InferOwnership(m)
		for _, f := range resolved.Functions {
			if strings.HasPrefix(f.Name, "cycle_") || f.Name == "caller" {
				if f.Parameters[0].Ownership != OwnershipConsume {
					t.Fatalf("%s: %s", f.Name, f.Parameters[0].Ownership)
				}
			}
		}
		// Inference finds the effect; flow checking then rejects double use.
		if err := Validate(m); err == nil || !strings.Contains(err.Error(), "used after consume") {
			t.Fatalf("cycle reuse error=%v", err)
		}
	}
}
