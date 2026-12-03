package kir

import "testing"

func TestMapSelectionKIR(t *testing.T) {
	tableType := MapType(TypeI8, DynamicArrayType(TypeString))
	for _, op := range []string{"map-pick", "map-omit"} {
		for _, keys := range []Type{ArrayType(0, TypeI8), ArrayType(4, TypeI8), DynamicArrayType(TypeI8)} {
			e := Expression{Op: op, Type: tableType, Arguments: []Expression{ownedVar("table", tableType), ownedVar("keys", keys)}}
			if err := validateMap(e); err != nil {
				t.Fatal(op, keys, err)
			}
			for _, change := range []func(*Expression){
				func(e *Expression) { e.Arguments = e.Arguments[:1] },
				func(e *Expression) { e.Arguments[1].Type = ArrayType(0, TypeU8) },
				func(e *Expression) { e.Arguments[1].Type = TypeI8 },
				func(e *Expression) { e.Type = MapType(TypeI8, TypeString) },
				func(e *Expression) { e.TypeArguments = []Type{TypeI8} },
			} {
				invalid := e
				invalid.Arguments = append([]Expression(nil), e.Arguments...)
				change(&invalid)
				if err := validateMap(invalid); err == nil {
					t.Fatalf("invalid selection accepted: %+v", invalid)
				}
			}
		}
	}
}

func TestMapOmitAssignmentStaging(t *testing.T) {
	table := MapType(TypeString, TypeI64)
	keys := DynamicArrayType(TypeString)
	input := ownedVar("table", table)
	omit := Expression{Op: "map-omit", Type: table, Arguments: []Expression{input, ownedVar("keys", keys)}}
	target := Statement{Op: "assign", Name: "table", Value: &omit}
	bindings := map[string]string{"table": "table", "keys": "keys"}
	if got := cppMapAssignmentBindings(target, Function{}, bindings)["table"]; got != "std::move(table)" {
		t.Fatal("independent key array prevented storage reuse", got)
	}
	omit.Arguments[1] = Expression{Op: "map-keys", Type: keys, Arguments: []Expression{input}}
	if got := cppMapAssignmentBindings(target, Function{}, bindings)["table"]; got != "table" {
		t.Fatal("selection moved storage before evaluating its own keys", got)
	}
}
