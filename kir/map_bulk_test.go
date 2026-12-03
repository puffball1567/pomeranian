package kir

import (
	"bytes"
	"strings"
	"testing"
)

func TestMapBulkValidationAndEmission(t *testing.T) {
	keys := []Type{TypeBool, TypeI8, TypeI16, TypeI32, TypeI64, TypeU8, TypeU16, TypeU32, TypeU64, TypeString}
	values := append(append([]Type(nil), keys...), TypeF32, TypeF64)
	for _, key := range keys {
		for _, value := range values {
			table := MapType(key, value)
			for _, op := range []string{"map-from-arrays", "map-merge"} {
				first, second, result := table, table, table
				if op == "map-from-arrays" {
					first, second, result = DynamicArrayType(key), DynamicArrayType(value), mapGetResult(table)
				}
				e := Expression{Op: op, Type: result, Arguments: []Expression{ownedVar("left", first), ownedVar("right", second)}}
				m := Module{Version: Version, Name: "bulk", Memory: MemoryHosted, Entry: "entry", Functions: []Function{
					{Name: "Bulk", Symbol: "bulk", Parameters: []Value{{Name: "left", Type: first}, {Name: "right", Type: second}}, Result: result, Body: []Statement{voidDiscard(e), ownedReturn(e)}},
					{Name: "Entry", Symbol: "entry", ExportC: true, Result: TypeI64, Body: []Statement{ownedReturn(Expression{Op: "constant", Type: TypeI64, Value: "0"})}},
				}}
				data, _, err := Encode(m)
				if err != nil {
					t.Fatal(key, value, op, err)
				}
				decoded, err := Decode(data)
				if err != nil {
					t.Fatal(err)
				}
				again, _, err := Encode(decoded)
				if err != nil || !bytes.Equal(data, again) {
					t.Fatal("unstable transport", err)
				}
				if _, err = EmitCPP(decoded); err != nil {
					t.Fatal(err)
				}
				if _, err = EmitGo(decoded, "bulk"); err == nil {
					t.Fatal("bulk escaped retained Go")
				}
				decoded.Memory = ""
				if Validate(decoded) == nil {
					t.Fatal("bulk escaped hosted profile")
				}
				code := emitCPPMap(e, []string{"left()", "right()"})
				if strings.Count(code, "left()") != 1 || strings.Count(code, "right()") != 1 || strings.Index(code, "left()") > strings.Index(code, "right()") || !strings.Contains(code, "const auto& kir_map_arg1") || strings.Contains(code, "kir_trap") {
					t.Fatal("staging", code)
				}
				if op == "map-from-arrays" {
					if !strings.Contains(code, "const auto& kir_map_arg0") || strings.Index(code, "size() !=") > strings.Index(code, "reserve(") {
						t.Fatal("checked read-only construction", code)
					}
					e.Arguments[1] = ownedCall("effect", second)
					if strings.Contains(emitCPPMap(e, []string{"left()", "right()"}), "const auto& kir_map_arg0") {
						t.Fatal("lost pre-effect array snapshot")
					}
				}
			}
		}
	}
	t.Log("240 signatures: construction and merge across all 120 concrete key/value profiles")
}

func TestMapBulkRejections(t *testing.T) {
	table := MapType(TypeI64, TypeString)
	for _, base := range []Expression{
		{Op: "map-from-arrays", Type: mapGetResult(table), Arguments: []Expression{ownedVar("keys", DynamicArrayType(TypeI64)), ownedVar("values", DynamicArrayType(TypeString))}},
		{Op: "map-merge", Type: table, Arguments: []Expression{ownedVar("left", table), ownedVar("right", table)}},
	} {
		for _, mutate := range []func(*Expression){
			func(e *Expression) { e.Arguments = nil }, func(e *Expression) { e.Arguments = e.Arguments[:1] }, func(e *Expression) { e.Arguments = append(e.Arguments, e.Arguments[0]) },
			func(e *Expression) { e.Type = TypeBool }, func(e *Expression) { e.Arguments[0].Type = TypeI64 }, func(e *Expression) { e.Arguments[1].Type = TypeString },
			func(e *Expression) { e.Name = "bad" }, func(e *Expression) { e.Target = "bad" }, func(e *Expression) { e.Value = "bad" }, func(e *Expression) { e.Operator = "bad" }, func(e *Expression) { e.Intrinsic = "bad" }, func(e *Expression) { e.Fields = []string{"bad"} }, func(e *Expression) { e.TypeArguments = []Type{TypeI64} },
		} {
			e := base
			e.Arguments = append([]Expression(nil), base.Arguments...)
			mutate(&e)
			if validateMap(e) == nil {
				t.Fatal("invalid bulk accepted", e)
			}
		}
	}
	for _, e := range []Expression{
		{Op: "map-from-arrays", Type: mapGetResult(MapType(TypeF32, TypeString)), Arguments: []Expression{ownedVar("keys", DynamicArrayType(TypeF32)), ownedVar("values", DynamicArrayType(TypeString))}},
		{Op: "map-from-arrays", Type: table, Arguments: []Expression{ownedVar("keys", DynamicArrayType(TypeI64)), ownedVar("values", DynamicArrayType(TypeString))}},
		{Op: "map-merge", Type: table, Arguments: []Expression{ownedVar("left", table), ownedVar("right", MapType(TypeI32, TypeString))}},
	} {
		if validateMap(e) == nil {
			t.Fatal("incompatible bulk accepted", e)
		}
	}
}

func TestMapBulkMoves(t *testing.T) {
	table := MapType(TypeI64, TypeString)
	e := Expression{Op: "map-merge", Type: table, Arguments: []Expression{ownedVar("left", table), ownedVar("right", table)}}
	s := Statement{Op: "assign", Name: "left", Value: &e}
	bindings := map[string]string{"left": "l0", "right": "l1"}
	if cppMapAssignmentBindings(s, Function{}, bindings)["left"] != "std::move(l0)" || bindings["left"] != "l0" {
		t.Fatal("missing safe reuse")
	}
	for _, right := range []Expression{ownedVar("left", table), ownedCall("unknown", table), {Op: "map-delete", Type: table, Arguments: []Expression{ownedVar("left", table), {Op: "constant", Type: TypeI64, Value: "0"}}}} {
		e.Arguments[1] = right
		if cppMapAssignmentBindings(s, Function{}, bindings)["left"] != "l0" {
			t.Fatal("observed old binding moved")
		}
	}
	e.Arguments[1] = ownedVar("right", table)
	f := Function{Parameters: []Value{{Name: "left", Type: table, Ownership: OwnershipBorrow}}}
	if cppMapAssignmentBindings(s, f, bindings)["left"] != "l0" {
		t.Fatal("borrowed map moved")
	}
}
