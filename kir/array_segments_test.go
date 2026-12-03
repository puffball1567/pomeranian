package kir

import (
	"strings"
	"testing"
)

func TestArraySegmentValidation(t *testing.T) {
	for _, op := range []string{"array-chunks", "array-windows"} {
		for _, element := range []Type{TypeBool, TypeString, DynamicArrayType(TypeI64)} {
			for _, input := range []Type{DynamicArrayType(element), ArrayType(0, element), ArrayType(3, element)} {
				args := []Expression{ownedVar("input", input), ownedVar("width", TypeU64)}
				e := Expression{Op: op, Type: arraySegmentResult(element), Arguments: args}
				if err := validateArraySegments(Function{}, e); err != nil {
					t.Fatal(op, input, err)
				}
				step := e
				step.Arguments = append(step.Arguments, ownedVar("step", TypeI16))
				if got, want := validateArraySegments(Function{}, step) == nil, op == "array-windows"; got != want {
					t.Fatalf("%s step accepted = %v, want %v", op, got, want)
				}
				for _, change := range []func(*Expression){
					func(e *Expression) { e.Arguments = e.Arguments[:1] },
					func(e *Expression) { e.Arguments[0].Type = TypeString },
					func(e *Expression) { e.Arguments[0].Type = DynamicArrayType(OwnedScalarType(TypeI64)) },
					func(e *Expression) { e.Arguments[1].Type = TypeF64 },
					func(e *Expression) { e.Type = DynamicArrayType(element) },
					func(e *Expression) { e.Name = "metadata" },
				} {
					bad := e
					bad.Arguments = append([]Expression(nil), e.Arguments...)
					change(&bad)
					if validateArraySegments(Function{}, bad) == nil {
						t.Fatal("accepted an invalid array segment", bad)
					}
				}
			}
		}
	}
}

func TestArraySegmentEmission(t *testing.T) {
	array := DynamicArrayType(TypeString)
	chunks := Expression{Op: "array-chunks", Type: arraySegmentResult(TypeString), Arguments: []Expression{
		ownedVar("input", array), ownedVar("width", TypeU64),
	}}
	code := emitCPPArraySegments(chunks, []string{"input", "width"})
	if !strings.Contains(code, "const auto& kir_segment_input = input;") || strings.Contains(code, "std::make_move_iterator") {
		t.Fatal("stable input should be borrowed for a pure width", code)
	}
	chunks.Arguments[1] = Expression{Op: "call", Type: TypeU64, Target: "size"}
	code = emitCPPArraySegments(chunks, []string{"input", "supply_width()"})
	if !strings.Contains(code, "auto kir_segment_input = input; const auto kir_segment_width_u64 = kir_segment_extent(supply_width());") ||
		!strings.Contains(code, "std::make_move_iterator(kir_segment_first)") {
		t.Fatal("effectful width should use a private snapshot whose elements can move", code)
	}
	windows := chunks
	windows.Op = "array-windows"
	windows.Arguments = append(windows.Arguments, Expression{Op: "call", Type: TypeI64, Target: "step"})
	code = emitCPPArraySegments(windows, []string{"input", "supply_width()", "supply_step()"})
	offset := 0
	for _, token := range []string{
		"const auto kir_segment_input = input", "supply_width()", "supply_step()", "kir_segment_step == 0",
		"kir_segment_width_u64 > kir_segment_size", "kir_segment_count > kir_segment_rows.max_size()",
		"kir_segment_rows.reserve(", "kir_segment_input.begin()", "kir_segment_step > kir_segment_last - kir_segment_start",
	} {
		position := strings.Index(code[offset:], token)
		if position < 0 || strings.Count(code, token) != 1 {
			t.Fatal("missing or misordered guard or operand", token, code)
		}
		offset += position + len(token)
	}
	if strings.Contains(code, "std::make_move_iterator") {
		t.Fatal("overlapping windows require independent copies", code)
	}
}
