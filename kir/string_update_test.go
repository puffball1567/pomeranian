package kir

import "testing"

func TestStringIndexedUpdates(t *testing.T) {
	right := Expression{Op: "string-literal", Type: TypeString, Value: "21"}
	for _, op := range []string{"array-update", "value-update"} {
		s := Statement{Op: op, Operator: "+", Value: &right}
		if err := validateIndexedWriteValue(TypeString, s); err != nil {
			t.Fatal(err)
		}
		for _, operator := range []string{"-", "*", "<<", "==", ""} {
			bad := s
			bad.Operator = operator
			if validateIndexedWriteValue(TypeString, bad) == nil {
				t.Fatal("accepted invalid string update")
			}
		}
		bad := s
		number := effectConstant(1)
		bad.Value = &number
		if validateIndexedWriteValue(TypeString, bad) == nil {
			t.Fatal("accepted implicit numeric conversion")
		}
	}
}
