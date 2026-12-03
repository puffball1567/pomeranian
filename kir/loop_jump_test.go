package kir

import (
	"bytes"
	"strings"
	"testing"
)

func TestLoopJumpRoundtripAndEmit(t *testing.T) {
	for _, tc := range []struct{ op, want string }{{"break", "1"}, {"continue", "3"}} {
		t.Run(tc.op, func(t *testing.T) {
			m := scalarWhileModule()
			m.Functions[0].Body[1].Body = append(m.Functions[0].Body[1].Body, Statement{Op: "block", Body: []Statement{{Op: tc.op}}})
			encoded, summary, err := Encode(m)
			if err != nil {
				t.Fatal(err)
			}
			if summary.StatementCount != 6 {
				t.Fatalf("missing jump in summary: %d", summary.StatementCount)
			}
			decoded, err := Decode(encoded)
			if err != nil {
				t.Fatal(err)
			}
			again, _, err := Encode(decoded)
			if err != nil || !bytes.Equal(encoded, again) {
				t.Fatal("jump roundtrip changed")
			}
			goSource, err := EmitGo(decoded, "generated")
			if err != nil {
				t.Fatal(err)
			}
			cppSource, err := EmitCPP(decoded)
			if err != nil {
				t.Fatal(err)
			}
			runGeneratedGo(t, goSource, tc.want)
			runGeneratedCPP(t, cppSource, tc.want)
		})
	}
}

func TestLoopJumpTermination(t *testing.T) {
	for _, first := range []string{"return", "break", "continue"} {
		for _, second := range []string{"return", "break", "continue"} {
			t.Run(first+"_"+second, func(t *testing.T) {
				m := scalarWhileModule()
				one := Expression{Op: "constant", Type: TypeU32, Value: "1"}
				branch := func(op string) Statement {
					if op == "return" {
						return ownedReturn(one)
					}
					return Statement{Op: op}
				}
				condition := Expression{Op: "constant", Type: TypeBool, Value: "true"}
				choice := Statement{Op: "if", Condition: &condition, Then: []Statement{branch(first)}, Else: []Statement{branch(second)}}
				m.Functions[0].Body[1].Body = []Statement{choice}
				if err := Validate(m); err != nil {
					t.Fatal(err)
				}
				m.Functions[0].Body[1].Body = append(m.Functions[0].Body[1].Body, ownedAssign("x", one))
				if err := Validate(m); err == nil || !strings.Contains(err.Error(), "follows return or loop jump") {
					t.Fatalf("mixed exits failed to terminate block: %v", err)
				}
			})
		}
	}
}

func TestLoopJumpValidationBoundaries(t *testing.T) {
	for _, op := range []string{"break", "continue"} {
		for _, tc := range []struct {
			name   string
			mutate func(*Module)
			want   string
		}{
			{"outside nested block", func(m *Module) { m.Functions[0].Body = []Statement{{Op: "block", Body: []Statement{{Op: op}}}} }, "enclosing loop"},
			{"after loop", func(m *Module) { m.Functions[0].Body[2] = Statement{Op: op} }, "enclosing loop"},
			{"named target", func(m *Module) { m.Functions[0].Body[1].Body = []Statement{{Op: op, Name: "outer"}} }, "unrelated fields"},
			{"payload", func(m *Module) {
				x := ownedVar("x", TypeU32)
				m.Functions[0].Body[1].Body = []Statement{{Op: op, Value: &x}}
			}, "unrelated fields"},
			{"body", func(m *Module) { m.Functions[0].Body[1].Body = []Statement{{Op: op, Body: []Statement{{Op: "break"}}}} }, "non-block"},
			{"unreachable assignment", func(m *Module) {
				m.Functions[0].Body[1].Body = append([]Statement{{Op: op}}, m.Functions[0].Body[1].Body...)
			}, "follows return or loop jump"},
			{"missing return", func(m *Module) {
				m.Functions[0].Body[1].Body = []Statement{{Op: op}}
				m.Functions[0].Body = m.Functions[0].Body[:2]
			}, "lacks a final return"},
		} {
			t.Run(op+"/"+tc.name, func(t *testing.T) {
				m := scalarWhileModule()
				tc.mutate(&m)
				if err := Validate(m); err == nil || !strings.Contains(err.Error(), tc.want) {
					t.Fatalf("got %v, want %s", err, tc.want)
				}
				if _, _, err := Encode(m); err == nil {
					t.Fatal("encode accepted invalid jump")
				}
				if _, err := EmitGo(m, "generated"); err == nil {
					t.Fatal("Go accepted invalid jump")
				}
				if _, err := EmitCPP(m); err == nil {
					t.Fatal("C++ accepted invalid jump")
				}
			})
		}
	}
}

func TestLoopJumpPreservesOuterOwnership(t *testing.T) {
	one := Expression{Op: "constant", Type: TypeU32, Value: "1"}
	x := ownedVar("x", OwnedScalarType(TypeU32))
	condition := Expression{Op: "constant", Type: TypeBool, Value: "false"}
	for _, op := range []string{"break", "continue"} {
		m := smallOwnedModule()
		loop := Statement{Op: "while", Condition: &condition, Body: []Statement{{Op: "block", Body: []Statement{{Op: op}}}}}
		m.Functions[3].Body = []Statement{ownedDeclare("x", ownedNew(one)), loop, ownedReturn(ownedRead(x))}
		if err := Validate(m); err != nil {
			t.Fatal(err)
		}
		m.Functions[3].Body = []Statement{ownedDeclare("x", ownedNew(one)), ownedDeclare("y", x), loop, ownedReturn(ownedRead(x))}
		if err := Validate(m); err == nil || !strings.Contains(err.Error(), "used after consume") {
			t.Fatalf("%s reset move state: %v", op, err)
		}
	}
}
