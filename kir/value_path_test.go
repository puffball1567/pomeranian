package kir

import (
	"bytes"
	"testing"
)

func pathIndex(e Expression) ValueStep { return ValueStep{Index: &e} }
func mixedPathType() Type {
	return RecordType([]RecordField{{"rows", ArrayType(2, RecordType([]RecordField{{"values", ArrayType(2, TypeU32)}}))}})
}
func mixedPath(i, j Expression) []ValueStep {
	return []ValueStep{{Field: "rows"}, pathIndex(i), {Field: "values"}, pathIndex(j)}
}
func pathRead(e Expression, path []ValueStep) Expression {
	for _, step := range path {
		typ, _ := valueStepType(e.Type, step)
		if step.Index != nil {
			e = Expression{Op: "array-index", Type: typ, Arguments: []Expression{e, *step.Index}}
		} else {
			e = Expression{Op: "record-field", Type: typ, Name: step.Field, Arguments: []Expression{e}}
		}
	}
	return e
}
func mixedPathModule() Module {
	typ := mixedPathType()
	value := effectConstant(42)
	path := mixedPath(ownedCall("index", TypeU32), effectConstant(0))
	return Module{Version: Version, Name: "paths", Entry: "result", Functions: []Function{
		{Name: "Result", Symbol: "result", Result: TypeU32, ExportC: true, Body: []Statement{{Op: "declare", Name: "data", Type: typ}, {Op: "value-set", Name: "data", Type: typ, Path: path, Value: &value}, ownedReturn(pathRead(ownedVar("data", typ), path))}},
		{Name: "Index", Symbol: "index", Result: TypeU32, Body: []Statement{ownedReturn(effectConstant(1))}},
	}}
}
func TestValuePathExecutionAndIdentity(t *testing.T) {
	m := mixedPathModule()
	before, _, err := Encode(m)
	if err != nil {
		t.Fatal(err)
	}
	decoded, err := Decode(before)
	if err != nil {
		t.Fatal(err)
	}
	for _, backend := range []Backend{BackendGo, BackendCPP} {
		code, err := EmitExecutable(decoded, backend)
		if err != nil {
			t.Fatal(err)
		}
		if got := runExecutableSource(t, backend, code); got != "42\n" {
			t.Fatal(got)
		}
		after, _, err := Encode(decoded)
		if err != nil || !bytes.Equal(before, after) {
			t.Fatal("path remapping changed input KIR")
		}
	}
}
func TestValuePathValidation(t *testing.T) {
	for _, mutate := range []func(*Statement){
		func(s *Statement) { s.Path = nil },
		func(s *Statement) { s.Path[0] = ValueStep{} },
		func(s *Statement) { s.Path[0].Index = &Expression{Op: "constant", Type: TypeU32, Value: "0"} },
		func(s *Statement) { s.Path[0].Field = "missing" },
		func(s *Statement) { s.Path[1] = pathIndex(effectConstant(2)) },
		func(s *Statement) { s.Path[1] = pathIndex(effectBool(true)) },
		func(s *Statement) { s.Path[1] = pathIndex(ownedVar("missing", TypeU32)) },
		func(s *Statement) { s.Path = append(s.Path, ValueStep{Field: "extra"}) },
		func(s *Statement) { s.Index = &Expression{Op: "constant", Type: TypeU32, Value: "0"} },
		func(s *Statement) { s.Fields = []string{"rows"} },
		func(s *Statement) { s.Value = nil },
		func(s *Statement) { s.Op = "assign" },
		func(s *Statement) { s.Operator = "+" },
		func(s *Statement) { s.Op = "value-update"; s.Operator = "==" },
		func(s *Statement) {
			s.Op = "value-update"
			s.Operator = "<<"
			*s.Value = Expression{Op: "constant", Type: TypeConstInt, Value: "-1"}
		},
	} {
		m := mixedPathModule()
		mutate(&m.Functions[0].Body[1])
		if Validate(m) == nil {
			t.Fatal("invalid value path accepted")
		}
	}
}
func TestValuePathSafetyTraversal(t *testing.T) {
	m := mixedPathModule()
	s := &m.Functions[0].Body[1]
	s.Path[3] = pathIndex(ownedRead(ownedNew(effectConstant(0))))
	if validateMemoryPolicy(m) == nil {
		t.Fatal("allocation in path bypassed memory policy")
	}
	if validateScalarLoop(Statement{Op: "while", Body: []Statement{*s}}) == nil {
		t.Fatal("owner in path bypassed loop gate")
	}
	m.Memory = MemoryHosted
	if err := validateMemoryPolicy(m); err != nil {
		t.Fatal(err)
	}
	s.Path[3] = pathIndex(ownedCall("mark", TypeU32))
	functions := map[string]Function{"mark": {Symbol: "mark", ForeignCPP: &ForeignCPP{Effects: "stateful"}}, "helper": {Symbol: "helper", Body: []Statement{*s}}, "caller": {Symbol: "caller", Body: []Statement{ownedReturn(ownedCall("helper", TypeU32))}}}
	effects := foreignStatefulFunctions(functions)
	if !effects["helper"] || !effects["caller"] {
		t.Fatal("path effect was lost")
	}
	owner := OwnedScalarType(TypeU32)
	consume := Function{Name: "Consume", Symbol: "consume", Result: TypeU32, Parameters: []Value{{Name: "x", Type: owner, Ownership: OwnershipConsume}}, Body: []Statement{ownedReturn(ownedRead(ownedVar("x", owner)))}}
	s.Path[3] = pathIndex(ownedCall("consume", TypeU32, ownedVar("x", owner)))
	helper := Function{Name: "Helper", Symbol: "helper", Result: TypeU32, Parameters: []Value{{Name: "x", Type: owner}}, Body: []Statement{*s, ownedReturn(effectConstant(0))}}
	if InferOwnership(Module{Functions: []Function{helper, consume}}).Functions[0].Parameters[0].Ownership != OwnershipConsume {
		t.Fatal("path owner transfer was not inferred")
	}
	flow := ownershipFlow{types: map[string]Type{"x": owner}, modes: map[string]OwnershipMode{"x": OwnershipConsume}, moved: map[string]bool{}}
	functions = map[string]Function{"consume": consume}
	if err := validateOwnershipStatements(helper, []Statement{*s}, &flow, functions); err != nil || !flow.moved["x"] {
		t.Fatalf("transfer: %v", err)
	}
	flow.moved["x"] = false
	rhs := ownedRead(ownedVar("x", owner))
	s.Value = &rhs
	if validateOwnershipStatements(helper, []Statement{*s}, &flow, functions) == nil {
		t.Fatal("RHS use after path consumption accepted")
	}
}
