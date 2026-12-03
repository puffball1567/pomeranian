package kir

import (
	"strings"
	"testing"
)

func TestArrayFindContract(t *testing.T) {
	for _, op := range []string{"array-find", "array-findLast", "array-findOr", "array-findLastOr"} {
		for _, element := range []Type{TypeI64, TypeBool, TypeString, ArrayType(2, TypeString), RecordType([]RecordField{{"label", TypeString}}), FunctionType(nil, TypeI64)} {
			arity := arrayAlgorithmArity(op)
			typ := RecordType([]RecordField{{"ok", TypeBool}, {"value", element}})
			if arity == 3 {
				typ = element
			}
			valid := Expression{Op: op, Type: typ, Arguments: []Expression{{Type: ArrayType(0, element)}, {Type: FunctionType([]Type{element}, TypeBool)}}}
			if arity == 3 {
				valid.Arguments = append(valid.Arguments, Expression{Type: element})
			}
			if err := validateArrayAlgorithm(valid); err != nil {
				t.Fatal(err)
			}
			for _, edit := range []func(*Expression){
				func(e *Expression) { e.Arguments = nil }, func(e *Expression) { e.Arguments = e.Arguments[:1] },
				func(e *Expression) { e.Arguments[0].Type = TypeI64 }, func(e *Expression) { e.Arguments[0].Type = ArrayType(4097, element) },
				func(e *Expression) { e.Arguments[1].Type = TypeI64 }, func(e *Expression) { e.Arguments[1].Type = FunctionType([]Type{TypeVoid}, TypeBool) },
				func(e *Expression) { e.Arguments[1].Type = FunctionType([]Type{element, TypeU8}, TypeBool) }, func(e *Expression) { e.Arguments[1].Type = FunctionType([]Type{element}, TypeI64) },
				func(e *Expression) { e.Type = TypeVoid }, func(e *Expression) { e.Name = "x" }, func(e *Expression) { e.Operator = "x" }, func(e *Expression) { e.Target = "x" }, func(e *Expression) { e.Value = "x" }, func(e *Expression) { e.Intrinsic = "x" }, func(e *Expression) { e.Fields = []string{"x"} }, func(e *Expression) { e.TypeArguments = []Type{TypeI64} },
			} {
				bad := valid
				bad.Arguments = append([]Expression(nil), valid.Arguments...)
				edit(&bad)
				if validateArrayAlgorithm(bad) == nil {
					t.Fatalf("accepted malformed %s %s", op, element)
				}
			}
			if arity == 3 {
				bad := valid
				bad.Arguments = append([]Expression(nil), valid.Arguments...)
				bad.Arguments[2].Type = TypeVoid
				if validateArrayAlgorithm(bad) == nil {
					t.Fatal("fallback mismatch accepted")
				}
			}
		}
	}
}

func TestArrayFindCaptureSequencing(t *testing.T) {
	for _, op := range []string{"array-find", "array-findLast", "array-findOr", "array-findLastOr"} {
		arity := arrayAlgorithmArity(op)
		e := Expression{Op: op, Type: RecordType([]RecordField{{"ok", TypeBool}, {"value", TypeI64}}), Arguments: []Expression{{Type: ArrayType(2, TypeI64)}, {Type: FunctionType([]Type{TypeString, TypeI64, TypeI64}, TypeBool)}}}
		args := []string{"input_effect()", "callback_effect()"}
		if arity == 3 {
			e.Type = TypeI64
			e.Arguments = append(e.Arguments, Expression{Type: TypeI64})
			args = append(args, "fallback_effect()")
		}
		e.Arguments = append(e.Arguments, Expression{Type: TypeString})
		args = append(args, "capture_effect()")
		if err := validateArrayAlgorithm(e); err != nil {
			t.Fatal(err)
		}
		if !expressionHasForeignEffects(e, nil) || needsCPPSequencing(e, nil) {
			t.Fatal("callback effect/staging")
		}
		out := emitCPPArrayAlgorithm(e, args)
		last := -1
		for _, name := range []string{"input_effect()", "callback_effect()", "capture_effect()"} {
			at := strings.Index(out, name)
			if strings.Count(out, name) != 1 || at <= last {
				t.Fatal("sequencing")
			}
			last = at
		}
		if arity == 3 && (strings.Count(out, "fallback_effect()") != 1 || strings.Index(out, "fallback_effect()") <= last) {
			t.Fatal("fallback before capture")
		}
		if !strings.Contains(out, "kir_find_capture_0, kir_find_input[kir_find_index], static_cast<std::int64_t>(kir_find_index)") {
			t.Fatal("callback capture/index arguments")
		}
	}
}
