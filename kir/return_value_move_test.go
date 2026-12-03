package kir

import (
	"reflect"
	"testing"
)

func TestCPPReturnValueMoveBindings(t *testing.T) {
	text := Expression{Op: "variable", Type: TypeString, Name: "text"}
	rowType := RecordType([]RecordField{{Name: "text", Type: TypeString}})
	row := Expression{Op: "variable", Type: rowType, Name: "row"}
	array := Expression{Op: "array-new", Type: ArrayType(1, rowType), Arguments: []Expression{row}}
	value := Expression{Op: "record-new", Type: RecordType([]RecordField{{Name: "text", Type: TypeString}, {Name: "rows", Type: array.Type}}), Fields: []string{"text", "rows"}, Arguments: []Expression{text, array}}
	bindings := map[string]string{"text": "l0", "row": "l1"}
	before := map[string]string{"text": "l0", "row": "l1"}
	got := cppReturnValueBindings(value, Function{}, bindings)
	if got["text"] != "std::move(l0)" || got["row"] != "std::move(l1)" || !reflect.DeepEqual(bindings, before) {
		t.Fatal("private return binding rewrite", got, bindings)
	}
	for _, mode := range []OwnershipMode{OwnershipAuto, OwnershipBorrow, OwnershipBorrowMut, OwnershipConsume} {
		f := Function{Parameters: []Value{{Name: "text", Type: TypeString, Ownership: mode}}}
		got := cppReturnValueBindings(value, f, bindings)
		if got["text"] != "l0" || got["row"] != "std::move(l1)" {
			t.Fatalf("mode %s: %v", mode, got)
		}
	}
	f := Function{Parameters: []Value{{Name: "text", Type: TypeString, Ownership: OwnershipValue}}}
	if got := cppReturnValueBindings(value, f, bindings); got["text"] != "std::move(l0)" {
		t.Fatal("private by-value parameter was not transferable", got)
	}
	// A source appearing in both an outer field and a nested builder must stay
	// intact for both reads, regardless of evaluation/layout order.
	duplicate := Expression{Op: "record-new", Type: RecordType([]RecordField{{Name: "text", Type: TypeString}, {Name: "words", Type: ArrayType(1, TypeString)}}), Fields: []string{"text", "words"}, Arguments: []Expression{text, {Op: "array-new", Type: ArrayType(1, TypeString), Arguments: []Expression{text}}}}
	if got := cppReturnValueBindings(duplicate, Function{}, bindings); !reflect.DeepEqual(got, bindings) {
		t.Fatal("duplicate source was moved", got)
	}
	for _, op := range []string{"call", "indirect-call", "optional-call", "record-field", "array-index", "intrinsic", "select", "future-operation"} {
		unknown := value
		unknown.Arguments = []Expression{text, {Op: op, Type: rowType, Arguments: []Expression{row}}}
		if got := cppReturnValueBindings(unknown, Function{}, bindings); !reflect.DeepEqual(got, bindings) {
			t.Fatalf("%s could read a moved source: %v", op, got)
		}
	}
	for _, whole := range []Expression{text, row, {Op: "call", Type: rowType}} {
		if got := cppReturnValueBindings(whole, Function{}, bindings); !reflect.DeepEqual(got, bindings) {
			t.Fatal("whole-value return lost normal return-value optimization", got)
		}
	}
}

func TestCPPReturnValueMoveStorageTypes(t *testing.T) {
	table := MapType(TypeString, DynamicArrayType(TypeI64))
	flags := DynamicArrayType(TypeBool)
	for _, typ := range []Type{
		TypeString, ArrayType(1, TypeString), RecordType([]RecordField{{Name: "text", Type: TypeString}}),
		ArrayType(2, RecordType([]RecordField{{Name: "words", Type: ArrayType(2, TypeString)}})),
		table, flags, RecordType([]RecordField{{Name: "flags", Type: flags}}), ArrayType(2, table),
	} {
		if !cppHeapStorageValue(typ) {
			t.Fatal("owning heap storage not recognized", typ)
		}
	}
	for _, typ := range []Type{
		TypeI64, ArrayType(0, TypeString), ArrayType(2, TypeI64), RecordType(nil),
		FunctionType([]Type{TypeString}, TypeString), Type("parameter:T"),
		DynamicArrayType(Type("owned:i64")), ArrayType(0, table),
	} {
		if cppHeapStorageValue(typ) {
			t.Fatal("unnecessary or unsupported move", typ)
		}
	}
}

func TestCPPCollectionStorageMoveBindings(t *testing.T) {
	table := MapType(TypeI64, DynamicArrayType(TypeString))
	flags := DynamicArrayType(TypeBool)
	fields := []RecordField{{Name: "table", Type: table}, {Name: "flags", Type: flags}}
	typ := RecordType(fields)
	root := Statement{Op: "declare", Name: "bundle", Type: typ}
	base := ownedVar(root.Name, typ)
	bindings := map[string]string{"table": "l1", "flags": "l2"}
	initializer := Expression{Op: "record-new", Type: typ,
		Fields: []string{"table", "flags"}, Arguments: []Expression{ownedVar("table", table), ownedVar("flags", flags)}}
	want := map[string]string{"table": "std::move(l1)", "flags": "std::move(l2)"}
	if got := cppReturnValueBindings(initializer, Function{}, bindings); !reflect.DeepEqual(got, want) {
		t.Fatal("return builder copied independent collections", got)
	}
	fn := Function{Parameters: []Value{{Name: "table", Type: table, Ownership: OwnershipBorrow}}}
	if got := cppReturnValueBindings(initializer, fn, bindings); got["table"] != "l1" || got["flags"] != want["flags"] {
		t.Fatal("return builder moved a parameter borrow", got)
	}

	body := []Statement{root}
	for _, field := range fields {
		projection := Expression{Op: "record-field", Name: field.Name, Type: field.Type, Arguments: []Expression{base}}
		body = append(body, Statement{Op: "declare", Name: field.Name, Type: field.Type, Value: &projection})
	}
	if got := cppProjectionMoves(body); !reflect.DeepEqual(got, map[int]bool{1: true, 2: true}) {
		t.Fatal("final collection projections copied both fields", got)
	}
	reuse := Statement{Op: "discard", Value: &base}
	if got := cppProjectionMoves(append(body, reuse)); len(got) != 0 {
		t.Fatal("a still-live collection aggregate was moved", got)
	}
}
