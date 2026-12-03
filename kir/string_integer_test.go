package kir

import "testing"

func TestStringIntegerContract(t *testing.T) {
	for _, typ := range []Type{TypeI8, TypeI16, TypeI32, TypeI64, TypeU8, TypeU16, TypeU32, TypeU64} {
		format := Expression{Op: "string-from-integer", Type: TypeString, Arguments: []Expression{{Op: "constant", Type: typ, Value: "0"}}}
		parse := Expression{Op: "string-parse-integer", Type: RecordType([]RecordField{{"ok", TypeBool}, {"value", typ}}), Arguments: []Expression{{Op: "string-literal", Type: TypeString, Value: "30"}}}
		for _, e := range []Expression{format, parse} {
			withBase := e
			withBase.Arguments = append(append([]Expression(nil), e.Arguments...), effectConstant(16))
			if err := validateStringInteger(withBase); err != nil {
				t.Fatal(err)
			}
			withBase.Arguments[1] = effectBool(true)
			if validateStringInteger(withBase) == nil {
				t.Fatal("boolean radix accepted")
			}
			if err := validateStringInteger(e); err != nil {
				t.Fatal(err)
			}
			bad := e
			bad.Name = "unexpected"
			if validateStringInteger(bad) == nil {
				t.Fatal("metadata accepted")
			}
			bad = e
			bad.Arguments = nil
			if validateStringInteger(bad) == nil {
				t.Fatal("missing operand accepted")
			}
			bad = e
			bad.Type = TypeBool
			if validateStringInteger(bad) == nil {
				t.Fatal("wrong result accepted")
			}
		}
	}
	for _, typ := range []Type{TypeBool, TypeString, TypeConstInt} {
		bad := Expression{Op: "string-parse-integer", Type: RecordType([]RecordField{{"ok", TypeBool}, {"value", typ}}), Arguments: []Expression{{Type: TypeString}}}
		if validateStringInteger(bad) == nil {
			t.Fatal("invalid parse target accepted")
		}
		bad = Expression{Op: "string-from-integer", Type: TypeString, Arguments: []Expression{{Type: typ}}}
		if validateStringInteger(bad) == nil {
			t.Fatal("invalid format source accepted")
		}
	}
}
