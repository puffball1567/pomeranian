package kir

import (
	"strings"
	"testing"
)

func TestMapReadKeyBorrowProof(t *testing.T) {
	row := RecordType([]RecordField{{"text", TypeString}})
	key := ownedVar("key", TypeString)
	field := Expression{Op: "record-field", Type: TypeString, Name: "text", Arguments: []Expression{ownedVar("row", row)}}
	for _, op := range []string{"map-get", "map-has", "map-delete"} {
		for _, operand := range []Expression{key, field} {
			table := MapType(TypeString, TypeI64)
			result := table
			if op == "map-get" {
				result = mapGetResult(TypeI64)
			} else if op == "map-has" {
				result = TypeBool
			}
			e := Expression{Op: op, Type: result, Arguments: []Expression{ownedVar("table", table), operand}}
			if err := validateMap(e); err != nil {
				t.Fatal("invalid key-staging fixture", err)
			}
			if !cppBorrowMapReadKey(e, 1) || cppBorrowMapReadKey(e, 0) {
				t.Fatal("stable string key not borrowed", op)
			}
			code := emitCPPMap(e, []string{"table", "key"})
			if !strings.Contains(code, "const auto& kir_map_arg1 = key;") {
				t.Fatal("key staging still copies", op, code)
			}
		}
	}
	for _, op := range []string{"call", "select", "array-index", "dynamic-read", "intrinsic", "future-operation"} {
		root := Expression{Op: op, Type: row}
		projection := field
		projection.Arguments = []Expression{root}
		e := Expression{Op: "map-get", Arguments: []Expression{ownedVar("table", MapType(TypeString, TypeI64)), projection}}
		if cppBorrowMapReadKey(e, 1) {
			t.Fatal("temporary key path borrowed", op)
		}
	}
	owner := RecordType([]RecordField{{"owner", OwnedScalarType(TypeI64)}, {"text", TypeString}})
	field.Arguments = []Expression{ownedVar("owner", owner)}
	for _, e := range []Expression{
		{Op: "map-get", Arguments: []Expression{{}, field}},
		{Op: "map-set", Arguments: []Expression{{}, key, {}}},
		{Op: "future-operation", Arguments: []Expression{{}, key}},
		{Op: "map-has", Arguments: []Expression{{}, ownedVar("key", TypeBool)}},
		{Op: "map-get", Arguments: []Expression{{}, {Op: "string-literal", Type: TypeString}}},
	} {
		if cppBorrowMapReadKey(e, 1) {
			t.Fatal("unsupported key staging borrowed", e.Op)
		}
	}
}
