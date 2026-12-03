package kir

import (
	"strconv"
	"strings"
	"testing"
)

func TestArraySpliceContract(t *testing.T) {
	integer := func(text string) Expression { return Expression{Op: "constant", Type: TypeI64, Value: text} }
	source := Expression{Op: "array-new", Type: ArrayType(2, TypeI64), Arguments: []Expression{integer("1"), integer("2")}}
	valid := Expression{Op: "array-splice", Type: ArrayType(3, TypeI64), Arguments: []Expression{source, integer("1"), integer("1"), integer("7"), integer("8")}}
	if err := validateArraySplice(valid); err != nil {
		t.Fatal(err)
	}
	for _, edit := range []func(*Expression){
		func(e *Expression) { e.Arguments = nil }, func(e *Expression) { e.Arguments = e.Arguments[:2] },
		func(e *Expression) { e.Arguments[0].Type = TypeI64 }, func(e *Expression) { e.Arguments[0].Type = ArrayType(4097, TypeI64) },
		func(e *Expression) { e.Type = ArrayType(2, TypeI64) }, func(e *Expression) { e.Type = ArrayType(3, TypeBool) },
		func(e *Expression) { e.Arguments[1] = integer("-1") }, func(e *Expression) { e.Arguments[1] = integer("3") },
		func(e *Expression) { e.Arguments[2] = integer("2") }, func(e *Expression) { e.Arguments[2] = integer("01") },
		func(e *Expression) { e.Arguments[1].Op = "variable" }, func(e *Expression) { e.Arguments[2].Type = TypeU64 },
		func(e *Expression) { e.Arguments[3].Type = TypeBool }, func(e *Expression) { e.Name = "x" }, func(e *Expression) { e.Value = "x" },
		func(e *Expression) { e.Target = "x" }, func(e *Expression) { e.Operator = "x" }, func(e *Expression) { e.Intrinsic = "x" },
		func(e *Expression) { e.Fields = []string{"x"} }, func(e *Expression) { e.TypeArguments = []Type{TypeI64} },
		func(e *Expression) { e.Arguments = append(e.Arguments, make([]Expression, 65)...) },
	} {
		bad := valid
		bad.Arguments = append([]Expression(nil), valid.Arguments...)
		edit(&bad)
		if validateArraySplice(bad) == nil {
			t.Fatal("accepted malformed splice")
		}
	}
	for _, test := range []struct{ n, start, removed, insert, result int }{{0, 0, 0, 0, 0}, {0, 0, 0, 1, 1}, {2, 0, 2, 0, 0}, {2, 2, 0, 1, 3}, {4096, 4096, 0, 0, 4096}, {1, 0, 0, 64, 65}} {
		e := Expression{Op: "array-splice", Type: ArrayType(uint64(test.result), TypeI64), Arguments: []Expression{{Type: ArrayType(uint64(test.n), TypeI64)}, integer(strconv.Itoa(test.start)), integer(strconv.Itoa(test.removed))}}
		for i := 0; i < test.insert; i++ {
			e.Arguments = append(e.Arguments, integer("1"))
		}
		if err := validateArraySplice(e); err != nil {
			t.Fatal(err)
		}
	}
}

func TestArraySpliceOwnSequencing(t *testing.T) {
	e := Expression{Op: "array-splice", Type: ArrayType(1, TypeI64), Arguments: []Expression{{Op: "call", Name: "source", Type: ArrayType(1, TypeI64)}, {Op: "constant", Type: TypeI64, Value: "0"}, {Op: "constant", Type: TypeI64, Value: "1"}, {Op: "call", Name: "insert", Type: TypeI64}}}
	if needsCPPSequencing(e, map[string]bool{"source": true, "insert": true}) {
		t.Fatal("extra staging")
	}
	out := emitCPPArraySplice(e, []string{"source_effect()", "0", "1", "insert_effect()"})
	if strings.Count(out, "source_effect()") != 1 || strings.Count(out, "insert_effect()") != 1 || strings.Index(out, "source_effect()") > strings.Index(out, "insert_effect()") {
		t.Fatal("sequencing")
	}
}
