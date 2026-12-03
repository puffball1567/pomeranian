package kir

import "testing"

func TestStringReplaceContract(t *testing.T) {
	literal := Expression{Op: "string-literal", Type: TypeString, Value: "6161"}
	for _, op := range []string{"string-replace", "string-replace-all", "string-includes"} {
		e := Expression{Op: op, Type: TypeString, Arguments: []Expression{literal, literal, literal}}
		if op == "string-includes" {
			e.Type = TypeBool
			e.Arguments = e.Arguments[:2]
		}
		if err := validateStringExpression(e); err != nil {
			t.Fatal(err)
		}
		bad := e
		bad.Type = TypeI64
		if validateStringExpression(bad) == nil {
			t.Fatal("accepted invalid result")
		}
		bad = e
		bad.Arguments = append([]Expression(nil), e.Arguments...)
		bad.Arguments[len(bad.Arguments)-1] = effectConstant(1)
		if validateStringExpression(bad) == nil {
			t.Fatal("accepted non-string operand")
		}
		bad = e
		bad.Arguments = bad.Arguments[:1]
		if validateStringExpression(bad) == nil {
			t.Fatal("accepted invalid arity")
		}
		bad = e
		bad.Value = "unexpected"
		if validateStringExpression(bad) == nil {
			t.Fatal("accepted literal payload")
		}
	}
}
