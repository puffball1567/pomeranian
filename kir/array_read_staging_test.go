package kir

import (
	"strings"
	"testing"
)

func TestCPPArrayReadOperandProof(t *testing.T) {
	pair := ArrayType(2, TypeString)
	record := RecordType([]RecordField{{"items", pair}})
	variable := ownedVar("value", record)
	field := Expression{Op: "record-field", Name: "items", Type: pair, Arguments: []Expression{variable}}
	nested := RecordType([]RecordField{{"inner", record}})
	inner := Expression{Op: "record-field", Name: "inner", Type: record, Arguments: []Expression{ownedVar("nested", nested)}}
	path := field
	path.Arguments = []Expression{inner}
	for _, e := range []Expression{ownedVar("pair", pair), variable, field, path} {
		if !cppStableValueOperand(e) {
			t.Fatal("stable value path rejected", e)
		}
	}
	for _, root := range []Expression{{Op: "call", Type: record}, {Op: "select", Type: record}, {Op: "dynamic-read", Type: record}, {Op: "array-index", Type: record}, {Op: "intrinsic", Type: record}, {Op: "future-operation", Type: record}} {
		e := field
		e.Arguments = []Expression{root}
		if cppStableValueOperand(e) {
			t.Fatal("temporary/external path borrowed", root.Op)
		}
	}
	owner := RecordType([]RecordField{{"items", pair}, {"owner", OwnedScalarType(TypeI64)}})
	field.Arguments = []Expression{ownedVar("owner", owner)}
	if cppStableValueOperand(field) {
		t.Fatal("owner-bearing record projection borrowed")
	}
	left := ownedVar("left", pair)
	right := ownedVar("right", pair)
	e := Expression{Op: "array-concat", Type: ArrayType(4, TypeString), Arguments: []Expression{left, right}}
	if cppArrayReadBinding(e, 0) != "const auto&" || cppArrayReadBinding(e, 1) != "const auto&" {
		t.Fatal("read-only operands snapshotted")
	}
	for _, op := range []string{"call", "indirect-call", "optional-call", "intrinsic", "future-operation", "array-flat"} {
		e.Arguments[1] = Expression{Op: op, Type: pair}
		if cppArrayReadBinding(e, 0) != "const auto" || cppArrayReadBinding(e, 1) != "const auto" {
			t.Fatal("unknown evaluation borrowed", op)
		}
	}
}
func TestCPPArrayReadLowering(t *testing.T) {
	word := ownedVar("text", TypeString)
	pair := ArrayType(2, TypeString)
	rows := ArrayType(2, pair)
	input := ownedVar("rows", rows)
	flat := Expression{Op: "array-flat", Type: ArrayType(4, TypeString), Arguments: []Expression{input}}
	code := emitCPPArrayFlat(flat, "rows")
	if !strings.Contains(code, "const auto& kir_flat_input = rows;") {
		t.Fatal(code)
	}
	flat.Arguments[0] = Expression{Op: "call", Type: rows}
	if code = emitCPPArrayFlat(flat, "Rows()"); !strings.Contains(code, "auto kir_flat_input = Rows();") ||
		!strings.Contains(code, "std::move(kir_flat_value)") || strings.Count(code, "Rows()") != 1 {
		t.Fatal(code)
	}
	dynamic := DynamicArrayType(DynamicArrayType(TypeString))
	flat.Arguments[0] = ownedVar("dynamic", dynamic)
	flat.Type = DynamicArrayType(TypeString)
	if code = emitCPPArrayFlat(flat, "dynamic"); !strings.Contains(code, "const auto& kir_flat_input") || strings.Contains(code, "std::make_move_iterator") {
		t.Fatal(code)
	}
	flat.Arguments[0] = ownedCall("Rows", dynamic)
	if code = emitCPPArrayFlat(flat, "Rows()"); !strings.Contains(code, "auto kir_flat_input = Rows();") ||
		!strings.Contains(code, "std::make_move_iterator(kir_flat_row.begin())") || strings.Count(code, "Rows()") != 1 {
		t.Fatal(code)
	}
	repeat := Expression{Op: "array-repeat", Type: ArrayType(2, TypeString), Arguments: []Expression{word, {Op: "constant", Type: TypeI64, Value: "2"}}}
	if code = emitCPPArrayBuild(repeat, []string{"text", "2"}); !strings.Contains(code, "const auto& kir_build_input = text;") {
		t.Fatal(code)
	}
	slice := Expression{Op: "array-slice", Type: pair, Arguments: []Expression{ownedVar("array", ArrayType(4, TypeString)), {Op: "constant", Type: TypeI64, Value: "1"}, {Op: "constant", Type: TypeI64, Value: "3"}}}
	if code = emitCPPArrayBuild(slice, []string{"array", "1", "3"}); !strings.Contains(code, "const auto& kir_build_input = array;") {
		t.Fatal(code)
	}
	concat := Expression{Op: "array-concat", Type: ArrayType(4, TypeString), Arguments: []Expression{ownedVar("first", pair), ownedVar("second", pair)}}
	if code = emitCPPArrayConcat(concat, []string{"first", "second"}); !strings.Contains(code, "const auto& kir_concat_arg0 = first;") || !strings.Contains(code, "const auto& kir_concat_arg1 = second;") || strings.Contains(code, "std::move(") {
		t.Fatal(code)
	}
	concat.Arguments[1] = Expression{Op: "call", Type: pair}
	if code = emitCPPArrayConcat(concat, []string{"first", "Second()"}); !strings.Contains(code, "auto kir_concat_arg0 = first; auto kir_concat_arg1 = Second();") ||
		!strings.Contains(code, "std::move(kir_concat_arg0[kir_concat_index])") || !strings.Contains(code, "std::move(kir_concat_arg1[kir_concat_index])") {
		t.Fatal(code)
	}
}

func TestCPPArrayReadSingleStaging(t *testing.T) {
	for _, op := range []string{"array-concat", "array-repeat", "array-slice", "array-flat"} {
		e := Expression{Op: op, Arguments: []Expression{{Op: "call", Target: "effect", Type: ArrayType(2, TypeI64)}, {Op: "constant", Type: TypeI64, Value: "0"}}}
		if needsCPPSequencing(e, map[string]bool{"effect": true}) {
			t.Fatal("transform staged twice", op)
		}
	}
}
