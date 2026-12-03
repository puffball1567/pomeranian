package kir

import (
	"bytes"
	"strings"
	"testing"
)

func TestFloatingIntegerValidationAndEmission(t *testing.T) {
	count := 0
	for _, from := range []Type{TypeF32, TypeF64} {
		for _, to := range []Type{TypeI8, TypeU8, TypeI16, TypeU16, TypeI32, TypeU32, TypeI64, TypeU64} {
			result := RecordType([]RecordField{{"ok", TypeBool}, {"value", to}})
			e := Expression{Op: "float-to-integer", Type: result, Arguments: []Expression{{Op: "variable", Name: "value", Type: from}}}
			entry := Expression{Op: "constant", Type: TypeI64, Value: "1"}
			m := Module{Version: Version, Name: "floatingInteger", Entry: "entry", Functions: []Function{
				{Name: "Convert", Symbol: "convert_value", Parameters: []Value{{Name: "value", Type: from}}, Result: result, Body: []Statement{ownedReturn(e)}},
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
				t.Fatal("unstable floating conversion transport", err)
			}
			cpp, err := EmitCPP(decoded)
			if err != nil || !strings.Contains(string(cpp), emitCPPFloatingInteger(e, "p0")) || !strings.Contains(string(cpp), "std::trunc(value)") {
				t.Fatal("missing checked conversion", err)
			}
			if _, err := EmitGo(decoded, "sample"); err == nil {
				t.Fatal("retained Go backend accepted floating conversion")
			}
			count++
		}
	}
	t.Logf("%d structural signatures, checked deterministic KIR transport; native execution is tested separately", count)
	valid := Expression{Op: "float-to-integer", Type: RecordType([]RecordField{{"ok", TypeBool}, {"value", TypeI64}}), Arguments: []Expression{{Op: "constant", Type: TypeF64, Value: "1.0"}}}
	for name, change := range map[string]func(*Expression){
		"missing argument": func(e *Expression) { e.Arguments = nil },
		"extra argument":   func(e *Expression) { e.Arguments = append(e.Arguments, e.Arguments[0]) },
		"integer argument": func(e *Expression) { e.Arguments[0].Type = TypeI64 },
		"scalar result":    func(e *Expression) { e.Type = TypeI64 },
		"floating result":  func(e *Expression) { e.Type = RecordType([]RecordField{{"ok", TypeBool}, {"value", TypeF64}}) },
		"wrong flag":       func(e *Expression) { e.Type = RecordType([]RecordField{{"ok", TypeI64}, {"value", TypeI64}}) },
		"wrong field":      func(e *Expression) { e.Type = RecordType([]RecordField{{"ok", TypeBool}, {"other", TypeI64}}) },
		"extra field": func(e *Expression) {
			e.Type = RecordType([]RecordField{{"extra", TypeBool}, {"ok", TypeBool}, {"value", TypeI64}})
		},
		"value metadata":     func(e *Expression) { e.Value = "1" },
		"name metadata":      func(e *Expression) { e.Name = "value" },
		"target metadata":    func(e *Expression) { e.Target = "i64" },
		"operator metadata":  func(e *Expression) { e.Operator = "truncate" },
		"intrinsic metadata": func(e *Expression) { e.Intrinsic = "cast" },
		"type arguments":     func(e *Expression) { e.TypeArguments = []Type{TypeI64} },
		"field metadata":     func(e *Expression) { e.Fields = []string{"value"} },
	} {
		t.Run(name, func(t *testing.T) {
			bad := valid
			bad.Arguments = append([]Expression(nil), valid.Arguments...)
			change(&bad)
			if validateFloatingInteger(bad) == nil {
				t.Fatal("invalid checked conversion accepted")
			}
		})
	}
	if got := emitCPPFloatingInteger(valid, "next_value()"); strings.Count(got, "next_value()") != 1 {
		t.Fatal("duplicated conversion evaluation", got)
	}
}
