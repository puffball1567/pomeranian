package kir

import "testing"

func TestNestedArrayIndexSafetyTraversal(t *testing.T) {
	m := nestedArrayWriteModule()
	s := &m.Functions[0].Body[1]
	s.Indices[1] = ownedRead(ownedNew(effectConstant(0)))
	if err := validateMemoryPolicy(m); err == nil {
		t.Fatal("allocation hidden in inner index bypassed freestanding policy")
	}
	loop := Statement{Op: "while", Body: []Statement{*s}}
	if err := validateScalarLoop(loop); err == nil {
		t.Fatal("owned inner index bypassed scalar-loop restriction")
	}
	m.Memory = MemoryHosted
	if err := validateMemoryPolicy(m); err != nil {
		t.Fatal(err)
	}

	// A helper whose only foreign effect occurs in a later index still affects
	// sibling call sequencing in every transitive caller.
	s.Indices[1] = ownedCall("mark", TypeU32)
	functions := map[string]Function{
		"mark":   {Symbol: "mark", ForeignCPP: &ForeignCPP{Effects: "stateful"}},
		"helper": {Symbol: "helper", Body: []Statement{*s}},
		"caller": {Symbol: "caller", Body: []Statement{ownedReturn(ownedCall("helper", TypeU32))}},
	}
	effects := foreignStatefulFunctions(functions)
	if !effects["helper"] || !effects["caller"] {
		t.Fatal("inner index effect lost in call graph")
	}
}

func TestNestedArrayIndexOwnershipOrder(t *testing.T) {
	owner := OwnedScalarType(TypeU32)
	consume := Function{Name: "Consume", Symbol: "consume", Result: TypeU32, Parameters: []Value{{Name: "x", Type: owner, Ownership: OwnershipConsume}}, Body: []Statement{ownedReturn(ownedRead(ownedVar("x", owner)))}}
	m := nestedArrayWriteModule()
	s := m.Functions[0].Body[1]
	s.Indices[1] = ownedCall("consume", TypeU32, ownedVar("x", owner))
	helper := Function{Name: "Helper", Symbol: "helper", Result: TypeU32, Parameters: []Value{{Name: "x", Type: owner}}, Body: []Statement{s, ownedReturn(effectConstant(0))}}
	inferred := InferOwnership(Module{Functions: []Function{helper, consume}})
	if inferred.Functions[0].Parameters[0].Ownership != OwnershipConsume {
		t.Fatal("inner index consumption was not inferred")
	}
	functions := map[string]Function{"consume": consume}
	flow := ownershipFlow{types: map[string]Type{"x": owner}, modes: map[string]OwnershipMode{"x": OwnershipConsume}, moved: map[string]bool{}}
	if err := validateOwnershipStatements(helper, []Statement{s}, &flow, functions); err != nil {
		t.Fatal(err)
	}
	if !flow.moved["x"] {
		t.Fatal("inner index did not transfer owner")
	}
	flow.moved["x"] = false
	value := ownedRead(ownedVar("x", owner))
	s.Value = &value
	if err := validateOwnershipStatements(helper, []Statement{s}, &flow, functions); err == nil {
		t.Fatal("RHS read after index consumption was accepted")
	}
}
