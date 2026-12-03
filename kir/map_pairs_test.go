package kir

import (
	"strings"
	"testing"
)

func TestMapPairsValidationAndEmission(t *testing.T) {
	keys := []Type{TypeBool, TypeI8, TypeI16, TypeI32, TypeI64, TypeU8, TypeU16, TypeU32, TypeU64, TypeString}
	values := append(append([]Type(nil), keys...), TypeF32, TypeF64,
		DynamicArrayType(TypeString),
		RecordType([]RecordField{{"count", TypeI64}, {"items", ArrayType(2, TypeString)}}),
		MapType(TypeString, TypeF64), FunctionType([]Type{TypeI64}, TypeI64))
	count := 0
	for _, key := range keys {
		for _, value := range values {
			table := MapType(key, value)
			pairs := DynamicArrayType(pairTupleType(key, value))
			for _, op := range []string{"map-pairs", "map-from-pairs"} {
				input, result := table, pairs
				if op == "map-from-pairs" {
					input, result = pairs, table
				}
				e := Expression{Op: op, Type: result, Arguments: []Expression{ownedVar("input", input)}}
				module := testRecordModule()
				module.Memory = MemoryHosted
				module.Functions = append(module.Functions, Function{
					Name: "Pairs", Symbol: "pairs", Parameters: []Value{{Name: "input", Type: input}}, Result: result,
					Body: []Statement{voidDiscard(e), ownedReturn(e)},
				})
				encoded, _, err := Encode(module)
				if err != nil {
					t.Fatal(key, value, op, err)
				}
				decoded, err := Decode(encoded)
				if err != nil {
					t.Fatal(err)
				}
				if _, err = EmitCPP(decoded); err != nil {
					t.Fatal(err)
				}
				if _, err = EmitGo(decoded, "pairs"); err == nil {
					t.Fatal("pair operation accepted by retained Go backend")
				}
				decoded.Memory = ""
				if Validate(decoded) == nil {
					t.Fatal("Map pair operation escaped hosted profile")
				}
				code := emitCPPMap(e, []string{"Input()"})
				if strings.Count(code, "Input()") != 1 || !strings.Contains(code, "const auto& kir_map_arg0") {
					t.Fatal("Map pair operand duplicated or copied", code)
				}
				count++
			}
		}
	}
	t.Logf("%d concrete pair conversion signatures", count)
}

func TestMapPairsRejections(t *testing.T) {
	table := MapType(TypeString, TypeI64)
	pairs := DynamicArrayType(pairTupleType(TypeString, TypeI64))
	for _, e := range []Expression{
		{Op: "map-pairs", Type: pairs, Arguments: []Expression{ownedVar("input", table)}},
		{Op: "map-from-pairs", Type: table, Arguments: []Expression{ownedVar("input", pairs)}},
	} {
		for _, mutate := range []func(*Expression){
			func(e *Expression) { e.Arguments = nil },
			func(e *Expression) { e.Arguments = append(e.Arguments, e.Arguments[0]) },
			func(e *Expression) { e.Type = TypeI64 },
			func(e *Expression) { e.Arguments[0].Type = TypeString },
			func(e *Expression) { e.Name = "ignored" },
			func(e *Expression) { e.Target = "ignored" },
			func(e *Expression) { e.Value = "ignored" },
			func(e *Expression) { e.Operator = "ignored" },
			func(e *Expression) { e.Intrinsic = "ignored" },
			func(e *Expression) { e.Fields = []string{"key"} },
			func(e *Expression) { e.TypeArguments = []Type{TypeI64} },
		} {
			bad := e
			bad.Arguments = append([]Expression(nil), e.Arguments...)
			mutate(&bad)
			if validateMap(bad) == nil {
				t.Fatal("invalid pair operation accepted", bad)
			}
		}
	}
	for _, shape := range []Type{
		mapEntryType(TypeString, TypeI64),
		pairTupleType(TypeI64, TypeString),
		RecordType([]RecordField{{"item_00", TypeString}}),
		RecordType([]RecordField{{"item_00", TypeString}, {"item_01", TypeI64}, {"item_02", TypeBool}}),
	} {
		e := Expression{Op: "map-from-pairs", Type: table, Arguments: []Expression{ownedVar("input", DynamicArrayType(shape))}}
		if validateMap(e) == nil {
			t.Fatal("invalid pair shape accepted", shape)
		}
	}
}
