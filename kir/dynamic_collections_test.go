package kir

import (
	"bytes"
	"strings"
	"testing"
)

func TestDynamicCollectionValidationAndEmission(t *testing.T) {
	count := 0
	for _, element := range []Type{TypeBool, TypeI8, TypeI16, TypeI32, TypeI64, TypeU8, TypeU16, TypeU32, TypeU64, TypeF32, TypeF64, TypeString} {
		typ := DynamicArrayType(element)
		for _, op := range []string{"dynamic-reversed", "dynamic-slice", "dynamic-index-of", "dynamic-last-index-of", "dynamic-includes"} {
			e := Expression{Op: op, Type: typ, Arguments: []Expression{{Op: "variable", Type: typ, Name: "values"}}}
			params := []Value{{Name: "values", Type: typ}}
			if op != "dynamic-reversed" && op != "dynamic-slice" {
				e.Type = TypeI64
				if op == "dynamic-includes" {
					e.Type = TypeBool
				}
				e.Arguments = append(e.Arguments, Expression{Op: "variable", Type: element, Name: "needle"})
				params = append(params, Value{Name: "needle", Type: element})
			}
			entry := Expression{Op: "constant", Type: TypeI64, Value: "1"}
			m := Module{Version: Version, Name: "dynamicCollections", Memory: MemoryHosted, Entry: "entry", Functions: []Function{
				{Name: "Operation", Symbol: "operation", Parameters: params, Result: e.Type, Body: []Statement{voidDiscard(e), ownedReturn(e)}},
				{Name: "Entry", Symbol: "entry", ExportC: true, Result: TypeI64, Body: []Statement{ownedReturn(entry)}},
			}}
			data, summary, err := Encode(m)
			if err != nil {
				t.Fatal(err)
			}
			decoded, err := Decode(data)
			if err != nil {
				t.Fatal(err)
			}
			again, next, err := Encode(decoded)
			if err != nil || summary != next || !bytes.Equal(data, again) {
				t.Fatal("unstable dynamic collection transport", err)
			}
			out, err := EmitCPP(decoded)
			if err != nil || !strings.Contains(string(out), "kir_dynamic_") {
				t.Fatal("missing dynamic collection emission", err)
			}
			if _, err := EmitGo(decoded, "sample"); err == nil {
				t.Fatal("retained Go accepted new dynamic operations")
			}
			count++
		}
	}
	t.Logf("%d concrete typed operation signatures; transport/emission, not native program count", count)
	valid := Expression{Op: "dynamic-slice", Type: DynamicArrayType(TypeI64), Arguments: []Expression{{Op: "variable", Type: DynamicArrayType(TypeI64), Name: "values"}, {Op: "constant", Type: TypeI64, Value: "-1"}}}
	for name, change := range map[string]func(*Expression){
		"unknown": func(e *Expression) { e.Op = "dynamic-unknown" }, "missing": func(e *Expression) { e.Arguments = nil },
		"wrong collection": func(e *Expression) { e.Arguments[0].Type = ArrayType(2, TypeI64) },
		"wrong result":     func(e *Expression) { e.Type = DynamicArrayType(TypeU64) },
		"start width":      func(e *Expression) { e.Arguments[1].Type = TypeI32 },
		"extra":            func(e *Expression) { e.Arguments = append(e.Arguments, e.Arguments[1], e.Arguments[1]) },
		"name":             func(e *Expression) { e.Name = "x" }, "value": func(e *Expression) { e.Value = "1" }, "target": func(e *Expression) { e.Target = "x" },
		"operator": func(e *Expression) { e.Operator = "slice" }, "intrinsic": func(e *Expression) { e.Intrinsic = "x" },
		"fields": func(e *Expression) { e.Fields = []string{"x"} }, "types": func(e *Expression) { e.TypeArguments = []Type{TypeI64} },
	} {
		t.Run(name, func(t *testing.T) {
			bad := valid
			bad.Arguments = append([]Expression(nil), valid.Arguments...)
			change(&bad)
			if validateDynamicCollection(bad) == nil {
				t.Fatal("invalid collection operation accepted")
			}
		})
	}
	for _, op := range []string{"dynamic-index-of", "dynamic-last-index-of", "dynamic-includes"} {
		want := TypeI64
		if op == "dynamic-includes" {
			want = TypeBool
		}
		e := Expression{Op: op, Type: want, Arguments: []Expression{valid.Arguments[0], {Op: "constant", Type: TypeI64, Value: "1"}}}
		if err := validateDynamicCollection(e); err != nil {
			t.Fatal(err)
		}
		for _, badType := range []Type{TypeBool, TypeI32, TypeF64} {
			bad := e
			bad.Arguments = append(append([]Expression(nil), e.Arguments...), Expression{Op: "constant", Type: badType, Value: "0"})
			if validateDynamicCollection(bad) == nil {
				t.Fatal("invalid search start accepted")
			}
		}
	}
	e := Expression{Op: "dynamic-slice", Type: valid.Type, Arguments: []Expression{valid.Arguments[0], {Op: "call", Type: TypeI64, Target: "start"}, {Op: "call", Type: TypeI64, Target: "end"}}}
	code := emitCPPDynamicArray(e, []string{"values()", "start()", "end()"})
	if strings.Contains(code, "const auto& kir_dynamic_arg0") || strings.Count(code, "values()") != 1 || strings.Index(code, "values()") > strings.Index(code, "start()") || strings.Index(code, "start()") > strings.Index(code, "end()") {
		t.Fatal("lost snapshot or operand ordering", code)
	}
}
