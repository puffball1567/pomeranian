package kir

import (
	"strings"
	"testing"
)

func TestMapCheckedWriteValidation(t *testing.T) {
	values := DynamicArrayType(TypeString)
	table := MapType(TypeI16, values)
	for _, op := range []string{"map-insert-if-absent", "map-replace", "map-exchange"} {
		e := Expression{Op: op, Type: mapGetResult(table), Arguments: []Expression{
			ownedVar("table", table), ownedVar("key", TypeI16), ownedVar("values", values),
		}}
		if op == "map-exchange" {
			e.Type = mapExchangeResult(table, values)
		}
		if err := validateMap(e); err != nil {
			t.Fatal(op, err)
		}
		for _, change := range []func(*Expression){
			func(e *Expression) { e.Arguments = e.Arguments[:2] },
			func(e *Expression) { e.Arguments[0].Type = values },
			func(e *Expression) { e.Arguments[1].Type = TypeI64 },
			func(e *Expression) { e.Arguments[2].Type = TypeString },
			func(e *Expression) { e.Type = table },
			func(e *Expression) { e.TypeArguments = []Type{values} },
		} {
			bad := e
			bad.Arguments = append([]Expression(nil), e.Arguments...)
			change(&bad)
			if validateMap(bad) == nil {
				t.Fatal("accepted invalid checked Map write", bad)
			}
		}
	}
}

func TestMapCheckedWriteEmission(t *testing.T) {
	table := MapType(TypeString, TypeString)
	e := Expression{Op: "map-exchange", Type: mapExchangeResult(table, TypeString), Arguments: []Expression{
		ownedVar("table", table), ownedVar("key", TypeString), ownedVar("value", TypeString),
	}}
	code := emitCPPMapCheckedWrite(e, []string{"table", "key", "value"})
	if !strings.Contains(code, "const auto& kir_write_key = key; const auto& kir_write_value = value;") ||
		!strings.Contains(code, "try_emplace(kir_write_key, kir_write_value)") ||
		!strings.Contains(code, "std::move(kir_write_item.first->second)") {
		t.Fatal("expected borrowed stable operands and a moved old value", code)
	}
	e.Arguments[2] = Expression{Op: "call", Type: TypeString, Target: "source"}
	code = emitCPPMapCheckedWrite(e, []string{"table", "key", "source()"})
	if !strings.Contains(code, "auto kir_write_key = key; auto kir_write_value = source();") ||
		strings.Count(code, "source()") != 1 ||
		!strings.Contains(code, "try_emplace(std::move(kir_write_key), std::move(kir_write_value))") {
		t.Fatal("expected staging before effectful value evaluation", code)
	}
	e.Op = "map-replace"
	e.Type = mapGetResult(table)
	code = emitCPPMapCheckedWrite(e, []string{"table", "key", "source()"})
	if !strings.Contains(code, "if (kir_write_item != kir_write_table.end())") ||
		strings.Contains(code, "try_emplace") {
		t.Fatal("replace must never insert a missing key", code)
	}
}
