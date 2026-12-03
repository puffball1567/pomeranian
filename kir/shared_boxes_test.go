package kir

import (
	"strings"
	"testing"
)

func sharedTestModule() Module {
	owner, weak := SharedBoxType(TypeI64), WeakBoxType(TypeI64)
	p := Expression{Op: "variable", Type: owner, Name: "p"}
	w := Expression{Op: "weak-new", Type: weak, Arguments: []Expression{p}}
	zero := Expression{Op: "constant", Type: TypeI64, Value: "0"}
	return Module{Version: Version, Name: "shared", Entry: "result", Memory: MemoryHosted, Functions: []Function{
		{Name: "Alias", Symbol: "alias", Parameters: []Value{{Name: "p", Type: owner}}, Result: owner, Body: []Statement{{Op: "return", Value: &p}}},
		{Name: "Observe", Symbol: "observe", Parameters: []Value{{Name: "p", Type: owner}}, Result: weak, Body: []Statement{{Op: "return", Value: &w}}},
		{Name: "Result", Symbol: "result", Result: TypeI64, ExportC: true, Body: []Statement{{Op: "return", Value: &zero}}},
	}}
}

func TestSharedBoxesValidationAndEmission(t *testing.T) {
	m := sharedTestModule()
	if err := Validate(m); err != nil {
		t.Fatal(err)
	}
	for _, f := range InferOwnership(m).Functions[:2] {
		if f.Parameters[0].Ownership != OwnershipBorrow {
			t.Fatal("shared handle read must infer a borrow")
		}
	}
	cpp, err := EmitCPP(m)
	if err != nil || !strings.Contains(string(cpp), "std::shared_ptr<const std::int64_t>") || !strings.Contains(string(cpp), "catch (const std::bad_alloc&)") || !strings.Contains(string(cpp), "// @borrows(p0)\n") {
		t.Fatal("shared lowering", err)
	}
	data, _, err := Encode(m)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := Decode(data); err != nil {
		t.Fatal(err)
	}
	if _, err := EmitGo(m, "sample"); err == nil {
		t.Fatal("unimplemented Go profile accepted shared handles")
	}
	for _, element := range []Type{TypeBool, TypeI8, TypeI16, TypeI32, TypeI64, TypeU8, TypeU16, TypeU32, TypeU64} {
		owner, weak := SharedBoxType(element), WeakBoxType(element)
		payload := Expression{Op: "constant", Type: element, Value: "1"}
		if element == TypeBool {
			payload.Value = "true"
		}
		p := Expression{Op: "variable", Type: owner, Name: "p"}
		w := Expression{Op: "variable", Type: weak, Name: "w"}
		snapshot := RecordType([]RecordField{{"ok", TypeBool}, {"value", element}})
		for _, e := range []Expression{
			{Op: "shared-new", Type: owner, Arguments: []Expression{payload}},
			{Op: "shared-nil", Type: owner}, {Op: "weak-nil", Type: weak},
			{Op: "weak-new", Type: weak, Arguments: []Expression{p}},
			{Op: "shared-has", Type: TypeBool, Arguments: []Expression{p}},
			{Op: "shared-read", Type: snapshot, Arguments: []Expression{p}},
			{Op: "weak-read", Type: snapshot, Arguments: []Expression{w}},
			{Op: "shared-equal", Type: TypeBool, Arguments: []Expression{p, p}},
			{Op: "weak-equal", Type: TypeBool, Arguments: []Expression{w, w}},
		} {
			if err := validateExpression(Function{}, e, map[string]Type{"p": owner, "w": weak}, nil, nil); err != nil {
				t.Fatal(element, e.Op, err)
			}
		}
		if isMoveOnly(owner) || isMoveOnly(weak) || !isOwnershipBearing(owner) || validArrayElementType(owner) || functionValueSlot(weak) || libraryValue(owner) || foreignValueType(owner) {
			t.Fatal("incorrect shared storage/ownership profile")
		}
	}
}

func TestSharedBoxesRejections(t *testing.T) {
	owner, weak := SharedBoxType(TypeI64), WeakBoxType(TypeI64)
	p := Expression{Op: "variable", Type: owner, Name: "p"}
	w := Expression{Op: "variable", Type: weak, Name: "w"}
	for i, e := range []Expression{
		{Op: "shared-new", Type: owner},
		{Op: "shared-new", Type: owner, Arguments: []Expression{{Op: "constant", Type: TypeBool, Value: "true"}}},
		{Op: "shared-nil", Type: weak}, {Op: "weak-nil", Type: owner},
		{Op: "shared-nil", Type: owner, Arguments: []Expression{p}},
		{Op: "weak-new", Type: weak, Arguments: []Expression{{Op: "shared-nil", Type: owner}}},
		{Op: "shared-has", Type: TypeBool, Arguments: []Expression{w}},
		{Op: "weak-read", Type: TypeI64, Arguments: []Expression{w}},
		{Op: "shared-read", Type: RecordType([]RecordField{{"ok", TypeBool}, {"value", TypeU64}}), Arguments: []Expression{p}},
		{Op: "shared-equal", Type: TypeBool, Arguments: []Expression{p, w}},
		{Op: "weak-equal", Type: TypeBool, Arguments: []Expression{w}},
		{Op: "shared-nil", Type: owner, Value: "unrelated"},
		{Op: "binary", Type: TypeBool, Operator: "==", Arguments: []Expression{p, p}},
	} {
		if err := validateExpression(Function{}, e, map[string]Type{"p": owner, "w": weak}, nil, nil); err == nil {
			t.Fatalf("accepted invalid shared operation %d", i)
		}
	}
	for _, element := range []Type{TypeString, TypeC128, TypeC64, owner, weak, RecordType([]RecordField{{"v", TypeI64}})} {
		if isSharedHandle(SharedBoxType(element)) || isSharedHandle(WeakBoxType(element)) {
			t.Fatal("cycles/general payload admitted", element)
		}
	}
	for _, edit := range []func(*Module){
		func(m *Module) { m.Memory = "" },
		func(m *Module) { m.Functions[0].ExportC = true },
		func(m *Module) { m.Functions[0].Result = TypeI64; m.Functions[0].ExportC = true },
		func(m *Module) { m.Functions[0].Parameters[0].Ownership = OwnershipBorrowMut },
	} {
		m := sharedTestModule()
		edit(&m)
		if err := Validate(m); err == nil {
			t.Fatal("invalid shared module accepted")
		}
	}
}
