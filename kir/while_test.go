package kir

import (
	"bytes"
	"strings"
	"testing"
)

func scalarWhileModule() Module {
	zero := Expression{Op: "constant", Type: TypeU32, Value: "0"}
	one := Expression{Op: "constant", Type: TypeU32, Value: "1"}
	three := Expression{Op: "constant", Type: TypeU32, Value: "3"}
	x := ownedVar("x", TypeU32)
	condition := Expression{Op: "binary", Type: TypeBool, Operator: "<", Arguments: []Expression{x, three}}
	update := Expression{Op: "binary", Type: TypeU32, Operator: "+", Arguments: []Expression{x, one}}
	return Module{Version: Version, Name: "scalar_while", Entry: "kir_result", Functions: []Function{{
		Name: "Result", Symbol: "kir_result", ExportC: true, Result: TypeU32,
		Body: []Statement{ownedDeclare("x", zero), {Op: "while", Condition: &condition, Body: []Statement{ownedAssign("x", update)}}, ownedReturn(x)},
	}}}
}

func TestWhileRoundtripAndEmit(t *testing.T) {
	m := scalarWhileModule()
	encoded, summary, err := Encode(m)
	if err != nil {
		t.Fatal(err)
	}
	if summary.StatementCount != 4 {
		t.Fatalf("while body not counted: %d", summary.StatementCount)
	}
	decoded, err := Decode(encoded)
	if err != nil {
		t.Fatal(err)
	}
	again, _, err := Encode(decoded)
	if err != nil || !bytes.Equal(encoded, again) {
		t.Fatal("while roundtrip changed")
	}
	goSource, err := EmitGo(decoded, "generated")
	if err != nil {
		t.Fatal(err)
	}
	cppSource, err := EmitCPP(decoded)
	if err != nil {
		t.Fatal(err)
	}
	runGeneratedGo(t, goSource, "3")
	runGeneratedCPP(t, cppSource, "3")
}

func TestWhileValidationBoundaries(t *testing.T) {
	for _, tc := range []struct {
		name   string
		mutate func(*Module)
		want   string
	}{
		{"missing condition", func(m *Module) { m.Functions[0].Body[1].Condition = nil }, "boolean"},
		{"integer condition", func(m *Module) { e := ownedVar("x", TypeU32); m.Functions[0].Body[1].Condition = &e }, "boolean"},
		{"unrelated fields", func(m *Module) { m.Functions[0].Body[1].Name = "bad" }, "unrelated"},
		{"body local escape", func(m *Module) {
			m.Functions[0].Body[1].Body = append(m.Functions[0].Body[1].Body, ownedDeclare("inside", ownedVar("x", TypeU32)))
			m.Functions[0].Body[2] = ownedReturn(ownedVar("inside", TypeU32))
		}, "not in scope"},
		{"body return not total", func(m *Module) {
			m.Functions[0].Body[1].Body = []Statement{ownedReturn(ownedVar("x", TypeU32))}
			m.Functions[0].Body = m.Functions[0].Body[:2]
		}, "lacks a final return"},
		{"break outside loop", func(m *Module) { m.Functions[0].Body = []Statement{{Op: "break"}} }, "enclosing loop"},
		{"continue outside loop", func(m *Module) { m.Functions[0].Body = []Statement{{Op: "continue"}} }, "enclosing loop"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			m := scalarWhileModule()
			tc.mutate(&m)
			if err := Validate(m); err == nil || !strings.Contains(err.Error(), tc.want) {
				t.Fatalf("got %v, want %s", err, tc.want)
			}
			if _, _, err := Encode(m); err == nil {
				t.Fatal("encode bypassed validation")
			}
			if _, err := EmitGo(m, "generated"); err == nil {
				t.Fatal("Go bypassed validation")
			}
			if _, err := EmitCPP(m); err == nil {
				t.Fatal("C++ bypassed validation")
			}
		})
	}
}

func TestCPPScalarSelfComparison(t *testing.T) {
	for _, typ := range ownedTestTypes {
		for _, op := range []string{"==", "!=", "<", "<=", ">", ">="} {
			if typ == TypeBool && op != "==" && op != "!=" {
				continue
			}
			x := ownedVar("x", typ)
			e := Expression{Op: "binary", Type: TypeBool, Operator: op, Arguments: []Expression{x, x}}
			got, err := emitCPPExpression(e, map[string]string{"x": "p0"}, nil)
			want := "false"
			if op == "==" || op == "<=" || op == ">=" {
				want = "true"
			}
			if err != nil || got != "(static_cast<void>(p0), "+want+")" {
				t.Fatalf("%s %s: got %q %v", typ, op, got, err)
			}
		}
	}
	call := ownedCall("probe", TypeU32)
	e := Expression{Op: "binary", Type: TypeBool, Operator: "==", Arguments: []Expression{call, call}}
	got, err := emitCPPExpression(e, nil, map[string]Function{"probe": {Name: "Probe", Symbol: "probe", Result: TypeU32}})
	if err != nil || strings.Count(got, "probe(") != 2 {
		t.Fatalf("calls must not be folded: %q %v", got, err)
	}
	// A local used only in a folded comparison must remain warning-clean.
	m := scalarWhileModule()
	x := ownedVar("x", TypeU32)
	condition := Expression{Op: "binary", Type: TypeBool, Operator: "==", Arguments: []Expression{x, x}}
	one := Expression{Op: "constant", Type: TypeU32, Value: "1"}
	zero := Expression{Op: "constant", Type: TypeU32, Value: "0"}
	m.Functions[0].Body = []Statement{ownedDeclare("x", one), {Op: "if", Condition: &condition, Then: []Statement{ownedReturn(one)}, Else: []Statement{ownedReturn(zero)}}}
	cpp, err := EmitCPP(m)
	if err != nil {
		t.Fatal(err)
	}
	runGeneratedCPP(t, cpp, "1")
}

func TestWhilePreservesOuterOwnershipState(t *testing.T) {
	one := Expression{Op: "constant", Type: TypeU32, Value: "1"}
	condition := Expression{Op: "constant", Type: TypeBool, Value: "false"}
	x := ownedVar("x", OwnedScalarType(TypeU32))
	loop := Statement{Op: "while", Condition: &condition, Body: []Statement{ownedReturn(one)}}
	m := smallOwnedModule()
	m.Functions[3].Body = []Statement{ownedDeclare("x", ownedNew(one)), loop, ownedReturn(ownedRead(x))}
	if err := Validate(m); err != nil {
		t.Fatal("untouched outer owner should survive scalar loop:", err)
	}
	m.Functions[3].Body = []Statement{ownedDeclare("x", ownedNew(one)), ownedDeclare("y", x), loop, ownedReturn(ownedRead(x))}
	if err := Validate(m); err == nil || !strings.Contains(err.Error(), "used after consume") {
		t.Fatalf("loop reset prior move state: %v", err)
	}
	// A scalar-returning call must not hide a consuming owner argument.
	consume := ownedCall("drain", TypeU32, x)
	m.Functions[3].Body = []Statement{ownedDeclare("x", ownedNew(one)), {Op: "while", Condition: &condition, Body: []Statement{{Op: "discard", Value: &consume}}}, ownedReturn(one)}
	if err := Validate(m); err == nil || !strings.Contains(err.Error(), "ownership backedges") {
		t.Fatalf("loop hid ownership effects in call: %v", err)
	}
}
