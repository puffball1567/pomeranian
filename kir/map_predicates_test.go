package kir

import (
	"strings"
	"testing"
)

func TestMapPredicateKIR(t *testing.T) {
	value := DynamicArrayType(TypeString)
	table := MapType(TypeU8, value)
	for _, op := range []string{"map-filter", "map-partition"} {
		result := table
		if op == "map-partition" {
			result = RecordType([]RecordField{{Name: "accepted", Type: table}, {Name: "rejected", Type: table}})
		}
		e := Expression{Op: op, Type: result, Arguments: []Expression{
			ownedVar("table", table),
			{Op: "function-ref", Type: FunctionType([]Type{TypeBool, value, TypeU8}, TypeBool)},
			ownedVar("enabled", TypeBool),
		}}
		if err := validateMapPredicate(Function{}, e); err != nil {
			t.Fatal(op, err)
		}
		for _, change := range []func(*Expression){
			func(e *Expression) { e.Arguments = e.Arguments[:1] },
			func(e *Expression) { e.Arguments[0].Type = value },
			func(e *Expression) { e.Arguments[1].Op = "function-nil" },
			func(e *Expression) { e.Arguments[1].Type = FunctionType([]Type{TypeBool, value, TypeI8}, TypeBool) },
			func(e *Expression) { e.Arguments[2].Type = TypeString },
			func(e *Expression) { e.Type = value },
			func(e *Expression) { e.TypeArguments = []Type{value} },
		} {
			bad := e
			bad.Arguments = append([]Expression(nil), e.Arguments...)
			change(&bad)
			if validateMapPredicate(Function{}, bad) == nil {
				t.Fatal("accepted invalid Map predicate", bad)
			}
		}
		out := emitCPPMapPredicate(e, []string{"input()", "callback()", "capture()"})
		if !strings.Contains(out, "kir_map_input = input(); const auto kir_map_predicate = callback(); const auto kir_map_capture_0 = capture();") ||
			!strings.Contains(out, "kir_map_predicate(kir_map_capture_0, kir_map_item->second, kir_map_item->first)") {
			t.Fatal("predicate was not staged or invoked in source order", out)
		}
		if op == "map-partition" && !strings.Contains(out, "kir_map_rejected.insert(kir_map_input.extract(kir_map_item))") {
			t.Fatal("partition must transfer rejected nodes", out)
		}
	}
}

func TestMapFilterAssignmentStaging(t *testing.T) {
	table := MapType(TypeI64, TypeI64)
	receiver := ownedVar("table", table)
	predicate := Expression{Op: "function-ref", Type: FunctionType([]Type{TypeI64}, TypeBool)}
	filter := Expression{Op: "map-filter", Type: table, Arguments: []Expression{receiver, predicate}}
	target := Statement{Op: "assign", Name: "table", Value: &filter}
	names := map[string]string{"table": "table"}
	if got := cppMapAssignmentBindings(target, Function{}, names)["table"]; got != "std::move(table)" {
		t.Fatal("noncapturing filter could not reuse table", got)
	}
	filter.Arguments[1].Type = FunctionType([]Type{table, TypeI64}, TypeBool)
	filter.Arguments = append(filter.Arguments, receiver)
	if got := cppMapAssignmentBindings(target, Function{}, names)["table"]; got != "table" {
		t.Fatal("filter moved a table before snapshotting it as a capture", got)
	}
}
