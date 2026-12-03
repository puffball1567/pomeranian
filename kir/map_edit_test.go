package kir

import (
	"strings"
	"testing"
)

func TestMapEditKIR(t *testing.T) {
	value := DynamicArrayType(TypeString)
	table := MapType(TypeString, value)
	receiver := ownedVar("table", table)
	key := ownedVar("key", TypeString)
	result := RecordType([]RecordField{
		{Name: "ok", Type: TypeBool}, {Name: "value", Type: value}, {Name: "rest", Type: table},
	})
	take := Expression{Op: "map-take", Type: result, Arguments: []Expression{receiver, key}}
	clear := Expression{Op: "map-clear", Type: table, Arguments: []Expression{receiver}}
	for _, valid := range []Expression{take, clear} {
		if err := validateMap(valid); err != nil {
			t.Fatal(err)
		}
	}
	for _, invalid := range []Expression{
		{Op: "map-take", Type: result, Arguments: []Expression{receiver}},
		{Op: "map-take", Type: result, Arguments: []Expression{receiver, ownedVar("key", TypeI64)}},
		{Op: "map-take", Type: mapGetResult(value), Arguments: take.Arguments},
		{Op: "map-take", Type: result, Arguments: take.Arguments, TypeArguments: []Type{TypeString}},
		{Op: "map-clear", Type: table, Arguments: take.Arguments},
		{Op: "map-clear", Type: MapType(TypeString, TypeI64), Arguments: clear.Arguments},
		{Op: "map-clear", Type: TypeString, Arguments: []Expression{key}},
	} {
		if err := validateMap(invalid); err == nil {
			t.Errorf("accepted invalid Map edit: %+v", invalid)
		}
	}
	body := emitCPPMap(take, []string{"receiver()", "key"})
	for _, part := range []string{
		"auto kir_map_arg0 = receiver();", "const auto& kir_map_arg1 = key;",
		".extract(kir_map_arg1)", "return {false, std::move(kir_map_arg0), {}};",
		"return {true, std::move(kir_map_arg0), std::move(kir_map_node.mapped())};",
	} {
		if !strings.Contains(body, part) {
			t.Errorf("take did not emit %q: %s", part, body)
		}
	}
	body = emitCPPMap(clear, []string{"receiver()"})
	if want := "(static_cast<void>(receiver()), " + cppType(table) + "{})"; body != want {
		t.Fatalf("clear must evaluate its receiver without staging a copy: %s", body)
	}
}
