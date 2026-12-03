package kir

import (
	"strconv"
	"testing"
)

func TestArrayCopyContract(t *testing.T) {
	constant := func(v int64) Expression {
		return Expression{Op: "constant", Type: TypeI64, Value: strconv.FormatInt(v, 10)}
	}
	typ := ArrayType(2, TypeI64)
	source := Expression{Op: "array-new", Type: typ, Arguments: []Expression{constant(1), constant(2)}}
	for _, op := range []string{"array-reversed", "array-with"} {
		e := Expression{Op: op, Type: typ, Arguments: []Expression{source}}
		if op == "array-with" {
			e.Arguments = append(e.Arguments, constant(0), constant(9))
		}
		m := testRecordModule()
		m.Functions[0].Body = []Statement{ownedReturn(Expression{Op: "array-index", Type: TypeI64, Arguments: []Expression{e, constant(0)}})}
		if _, err := EmitCPP(m); err != nil {
			t.Fatal(err)
		}
		if _, err := EmitGo(m, "sample"); err == nil {
			t.Fatal("Go accepted native array copy")
		}
		bad := e
		bad.Type = ArrayType(3, TypeI64)
		if validateArrayCopy(bad) == nil {
			t.Fatal("shape mismatch accepted")
		}
		bad = e
		bad.Name = "ignored"
		if validateArrayCopy(bad) == nil {
			t.Fatal("metadata accepted")
		}
		if op == "array-with" {
			for _, index := range []Expression{constant(-1), constant(2), effectBool(true)} {
				bad = e
				bad.Arguments = append([]Expression(nil), e.Arguments...)
				bad.Arguments[1] = index
				if validateArrayCopy(bad) == nil {
					t.Fatal("invalid index accepted")
				}
			}
		}
	}
}
