package kir

import (
	"bytes"
	"testing"
)

// Structural source interfaces deliberately use existing canonical value
// records and function values rather than coupling KIR to frontend names.
func structuralInterfaceModule() Module {
	callback := FunctionType([]Type{TypeU32}, TypeU32)
	iface := RecordType([]RecordField{{"run", callback}})
	x := ownedVar("x", TypeU32)
	method := Expression{Op: "record-field", Name: "run", Type: callback, Arguments: []Expression{ownedVar("value", iface)}}
	implementation := func(target string) Expression {
		return Expression{Op: "record-new", Type: iface, Fields: []string{"run"}, Arguments: []Expression{callableRef(target, []Type{TypeU32}, TypeU32)}}
	}
	apply := func(target string) Expression {
		return ownedCall("apply", TypeU32, implementation(target), effectConstant(5))
	}
	return Module{Version: Version, Name: "interfaces", Entry: "result", Functions: []Function{
		{Name: "Inc", Symbol: "inc", Result: TypeU32, Parameters: []Value{{Name: "x", Type: TypeU32}}, Body: []Statement{ownedReturn(effectBinary("+", TypeU32, x, effectConstant(1)))}},
		{Name: "Twice", Symbol: "twice", Result: TypeU32, Parameters: []Value{{Name: "x", Type: TypeU32}}, Body: []Statement{ownedReturn(effectBinary("*", TypeU32, x, effectConstant(2)))}},
		{Name: "Apply", Symbol: "apply", Result: TypeU32, Parameters: []Value{{Name: "value", Type: iface}, {Name: "x", Type: TypeU32}}, Body: []Statement{ownedReturn(callableInvoke(method, x))}},
		{Name: "result", Symbol: "result", Result: TypeU32, ExportC: true, Body: []Statement{ownedReturn(effectBinary("+", TypeU32, apply("inc"), apply("twice")))}},
	}}
}

func TestStructuralInterfaceRepresentation(t *testing.T) {
	m := structuralInterfaceModule()
	before, _, err := Encode(m)
	if err != nil {
		t.Fatal(err)
	}
	decoded, err := Decode(before)
	if err != nil {
		t.Fatal(err)
	}
	after, _, err := Encode(decoded)
	if err != nil || !bytes.Equal(before, after) {
		t.Fatal("noncanonical structural interface round trip", err)
	}
	cpp, err := EmitCPP(decoded)
	if err != nil {
		t.Fatal(err)
	}
	if bytes.Contains(cpp, []byte("std::function")) || bytes.Contains(cpp, []byte("new ")) || bytes.Contains(cpp, []byte("shared_ptr")) {
		t.Fatal("value interface introduced runtime ownership or allocation")
	}
	// A method call keeps its checked function signature after type erasure.
	m.Functions[2].Body[0].Value.Arguments[1] = effectBool(true)
	if Validate(m) == nil {
		t.Fatal("wrong dynamic method argument accepted")
	}
	// C linkage cannot expose structural interface records.
	m = structuralInterfaceModule()
	m.Functions[2].ExportC = true
	if Validate(m) == nil {
		t.Fatal("uncontracted public interface ABI accepted")
	}
}
