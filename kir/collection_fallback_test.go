package kir

import "testing"

func TestCollectionFallbackKIR(t *testing.T) {
	payload := DynamicArrayType(TypeString)
	for _, tc := range []struct {
		op                   string
		receiver, key, value Type
	}{
		{"map-get-or", MapType(TypeString, payload), TypeString, payload},
		{"sequence-at-or", ArrayType(0, payload), TypeU64, payload},
		{"sequence-read-or", DynamicArrayType(payload), TypeI64, payload},
		{"sequence-at-or", TypeString, TypeI8, TypeU8},
	} {
		t.Run(tc.op+"/"+string(tc.receiver), func(t *testing.T) {
			e := Expression{Op: tc.op, Type: tc.value, Arguments: []Expression{
				ownedVar("input", tc.receiver), ownedVar("key", tc.key), ownedVar("fallback", tc.value),
			}}
			check := func(e Expression) error {
				if tc.op == "map-get-or" {
					return validateMap(e)
				}
				return validateSequenceAccess(Function{}, e)
			}
			if err := check(e); err != nil {
				t.Fatal(err)
			}
			for _, mutate := range []func(*Expression){
				func(e *Expression) { e.Arguments = e.Arguments[:2] },
				func(e *Expression) { e.Arguments[1].Type = TypeF64 },
				func(e *Expression) { e.Arguments[2].Type = TypeBool },
				func(e *Expression) { e.Type = TypeBool },
				func(e *Expression) { e.TypeArguments = []Type{tc.value} },
			} {
				invalid := e
				invalid.Arguments = append([]Expression(nil), e.Arguments...)
				mutate(&invalid)
				if err := check(invalid); err == nil {
					t.Fatalf("malformed fallback accepted: %+v", invalid)
				}
			}
		})
	}
}
