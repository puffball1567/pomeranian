package kir

import "fmt"

func nativeEnumFlags(op string) bool {
	switch op {
	case "enum-or", "enum-and", "enum-xor", "enum-not", "enum-without", "enum-has-all", "enum-has-any":
		return true
	}
	return false
}
func nativeEnumFlagPredicate(op string) bool { return op == "enum-has-all" || op == "enum-has-any" }

func validateNativeEnumFlags(e Expression) error {
	count := 2
	if e.Op == "enum-not" {
		count = 1
	}
	if !nativeEnumFlags(e.Op) || len(e.Arguments) != count || e.Name != "" || e.Target != "" || e.Value != "" || e.Operator != "" || e.Intrinsic != "" || len(e.Fields) != 0 || len(e.TypeArguments) != 0 {
		return fmt.Errorf("enum flags require matching arity without unrelated metadata")
	}
	typ := e.Arguments[0].Type
	if !isNativeEnum(typ) {
		return fmt.Errorf("enum flags require a concrete native scoped enum")
	}
	if count == 2 && e.Arguments[1].Type != typ {
		return fmt.Errorf("enum flag operands must have the same nominal enum identity")
	}
	want := typ
	if nativeEnumFlagPredicate(e.Op) {
		want = TypeBool
	}
	if e.Type != want {
		return fmt.Errorf("enum flag result type mismatch")
	}
	return nil
}
