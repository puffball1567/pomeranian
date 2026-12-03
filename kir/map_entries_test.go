package kir

import (
	"strings"
	"testing"
)

func TestMapEntriesValidationAndEmission(t *testing.T) {
	keys := []Type{TypeBool, TypeI8, TypeI16, TypeI32, TypeI64, TypeU8, TypeU16, TypeU32, TypeU64, TypeString}
	values := append(append([]Type(nil), keys...), TypeF32, TypeF64)
	for _, key := range keys {
		for _, value := range values {
			table := MapType(key, value)
			entries := DynamicArrayType(mapEntryType(key, value))
			for _, op := range []string{"map-entries", "map-from-entries"} {
				input, result := table, entries
				if op == "map-from-entries" {
					input, result = entries, table
				}
				e := Expression{Op: op, Type: result, Arguments: []Expression{ownedVar("input", input)}}
				m := Module{Version: Version, Name: "entries", Memory: MemoryHosted, Entry: "entry", Functions: []Function{{Name: "Convert", Symbol: "convert", Parameters: []Value{{Name: "input", Type: input}}, Result: result, Body: []Statement{voidDiscard(e), ownedReturn(e)}}, {Name: "Entry", Symbol: "entry", ExportC: true, Result: TypeI64, Body: []Statement{ownedReturn(Expression{Op: "constant", Type: TypeI64, Value: "0"})}}}}
				data, _, err := Encode(m)
				if err != nil {
					t.Fatal(key, value, op, err)
				}
				decoded, err := Decode(data)
				if err != nil {
					t.Fatal(err)
				}
				if _, err = EmitCPP(decoded); err != nil {
					t.Fatal(err)
				}
				if _, err = EmitGo(decoded, "entries"); err == nil {
					t.Fatal("entries escaped retained Go")
				}
				decoded.Memory = ""
				if Validate(decoded) == nil {
					t.Fatal("entries escaped hosted profile")
				}
				code := emitCPPMap(e, []string{"input()"})
				if strings.Count(code, "input()") != 1 || !strings.Contains(code, "const auto& kir_map_arg0") || strings.Contains(code, "kir_trap") {
					t.Fatal("snapshot staging", code)
				}
			}
		}
	}
	t.Log("240 concrete Map/entries conversion signatures")
}

func TestMapEntriesRejections(t *testing.T) {
	table := MapType(TypeI64, TypeString)
	entries := DynamicArrayType(mapEntryType(TypeI64, TypeString))
	for _, base := range []Expression{{Op: "map-entries", Type: entries, Arguments: []Expression{ownedVar("input", table)}}, {Op: "map-from-entries", Type: table, Arguments: []Expression{ownedVar("input", entries)}}} {
		for _, mutate := range []func(*Expression){func(e *Expression) { e.Arguments = nil }, func(e *Expression) { e.Arguments = append(e.Arguments, e.Arguments[0]) }, func(e *Expression) { e.Type = TypeI64 }, func(e *Expression) { e.Arguments[0].Type = TypeString }, func(e *Expression) { e.Name = "bad" }, func(e *Expression) { e.Target = "bad" }, func(e *Expression) { e.Value = "bad" }, func(e *Expression) { e.Operator = "bad" }, func(e *Expression) { e.Intrinsic = "bad" }, func(e *Expression) { e.Fields = []string{"bad"} }, func(e *Expression) { e.TypeArguments = []Type{TypeI64} }} {
			e := base
			e.Arguments = append([]Expression(nil), base.Arguments...)
			mutate(&e)
			if validateMap(e) == nil {
				t.Fatal("invalid entries accepted", e)
			}
		}
	}
	for _, shape := range []Type{RecordType(nil), RecordType([]RecordField{{"key", TypeI64}}), RecordType([]RecordField{{"key", TypeI64}, {"value", TypeString}, {"extra", TypeBool}}), mapEntryType(TypeF64, TypeString), mapEntryType(TypeString, TypeString)} {
		e := Expression{Op: "map-from-entries", Type: table, Arguments: []Expression{ownedVar("input", DynamicArrayType(shape))}}
		if validateMap(e) == nil {
			t.Fatal("wrong entry shape accepted", shape)
		}
	}
}
