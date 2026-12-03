package kir

import "testing"

func TestCPPContractEqualityGuard(t *testing.T) {
	proof := cppContractProof{equalityGuards: true}
	left := Expression{Op: "variable", Type: TypeU16, Name: "left"}
	right := Expression{Op: "variable", Type: TypeU16, Name: "right"}
	guard := Expression{Op: "binary", Type: TypeBool, Operator: "==", Arguments: []Expression{left, right}}
	out := proof.guard(guard)
	if out.Operator != "&&" || out.Arguments[0].Operator != "<=" || out.Arguments[1].Operator != "<=" ||
		out.Arguments[0].Arguments[0].Name != "left" || out.Arguments[1].Arguments[0].Name != "right" {
		t.Fatalf("equality did not produce both bounds: %+v", out)
	}
	if guard.Operator != "==" || guard.Arguments[0].Name != "left" {
		t.Fatal("C++ guard emission changed the original expression")
	}
	guard.Operator = "!="
	out = proof.guard(guard)
	if out.Operator != "||" || out.Arguments[0].Operator != "<" || out.Arguments[1].Operator != "<" {
		t.Fatal("inequality did not expose both ordered alternatives")
	}
	guard.Operator = "=="
	guard.Arguments[1] = Expression{Op: "call", Type: TypeU16, Target: "once"}
	if result := proof.guard(guard); result.Operator != "==" {
		t.Fatal("a call operand could be evaluated twice")
	}
}
