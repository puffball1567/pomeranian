package kir

import (
	"bytes"
	"strings"
	"testing"
)

func TestDynamicSpliceValidationAndEmission(t *testing.T) {
	profiles := 0
	for _, element := range []Type{TypeBool, TypeI8, TypeI16, TypeI32, TypeI64, TypeU8, TypeU16, TypeU32, TypeU64, TypeF32, TypeF64, TypeString, ParameterType("T")} {
		for _, inserted := range []int{0, 1, 2, 64} {
			typ := DynamicArrayType(element)
			e := Expression{Op: "dynamic-splice", Type: typ, Arguments: []Expression{ownedVar("xs", typ), ownedVar("start", TypeI64), ownedVar("count", TypeI64)}}
			params := []Value{{Name: "xs", Type: typ}, {Name: "start", Type: TypeI64}, {Name: "count", Type: TypeI64}, {Name: "item", Type: element}}
			args := []string{"input()", "start()", "count()"}
			for i := 0; i < inserted; i++ {
				e.Arguments = append(e.Arguments, ownedVar("item", element))
				args = append(args, "item()")
			}
			f := Function{Name: "Splice", Symbol: "splice", Parameters: params, Result: typ, Body: []Statement{voidDiscard(e), ownedReturn(e)}}
			if element == ParameterType("T") {
				f.TypeParameters = []TypeParameter{{Name: "T", Constraint: "any"}}
			}
			m := Module{Version: Version, Name: "splice", Memory: MemoryHosted, Entry: "entry", Functions: []Function{f, {Name: "Entry", Symbol: "entry", ExportC: true, Result: TypeI64, Body: []Statement{ownedReturn(Expression{Op: "constant", Type: TypeI64, Value: "0"})}}}}
			data, _, err := Encode(m)
			if err != nil {
				t.Fatal(element, inserted, err)
			}
			decoded, err := Decode(data)
			if err != nil {
				t.Fatal(err)
			}
			again, _, err := Encode(decoded)
			if err != nil || !bytes.Equal(data, again) {
				t.Fatal("unstable splice transport", err)
			}
			if _, err = EmitCPP(decoded); err != nil {
				t.Fatal(err)
			}
			if _, err = EmitGo(decoded, "splice"); err == nil {
				t.Fatal("dynamic splice escaped to retained Go")
			}
			decoded.Memory = ""
			if Validate(decoded) == nil {
				t.Fatal("dynamic splice escaped hosted storage")
			}
			code := emitCPPDynamicArray(e, args)
			if strings.Count(code, "input()") != 1 || strings.Count(code, "start()") != 1 || strings.Count(code, "count()") != 1 || strings.Count(code, "item()") != inserted || strings.Index(code, "input()") > strings.Index(code, "start()") || strings.Index(code, "start()") > strings.Index(code, "count()") || strings.Contains(code, "kir_trap") || !strings.Contains(code, "max_size() - kir_splice_retained") {
				t.Fatal("lost checked sizing or ordered single evaluation", code)
			}
			profiles++
		}
	}
	t.Logf("%d concrete/generic splice signatures at 0/1/2/64 inserted elements", profiles)
}

func TestDynamicSpliceRejections(t *testing.T) {
	array := DynamicArrayType(TypeI64)
	base := Expression{Op: "dynamic-splice", Type: array, Arguments: []Expression{ownedVar("xs", array), ownedVar("start", TypeI64), ownedVar("count", TypeI64), ownedVar("item", TypeI64)}}
	for _, mutate := range []func(*Expression){
		func(e *Expression) { e.Arguments = nil }, func(e *Expression) { e.Arguments = e.Arguments[:2] },
		func(e *Expression) {
			for len(e.Arguments) < 68 {
				e.Arguments = append(e.Arguments, e.Arguments[3])
			}
		},
		func(e *Expression) { e.Arguments[0].Type = ArrayType(2, TypeI64) },
		func(e *Expression) { e.Arguments[1].Type = TypeU64 }, func(e *Expression) { e.Arguments[2].Type = TypeBool }, func(e *Expression) { e.Arguments[3].Type = TypeU64 },
		func(e *Expression) { e.Type = DynamicArrayType(TypeU64) },
		func(e *Expression) { e.Name = "bad" }, func(e *Expression) { e.Target = "bad" }, func(e *Expression) { e.Value = "bad" }, func(e *Expression) { e.Operator = "bad" }, func(e *Expression) { e.Intrinsic = "bad" }, func(e *Expression) { e.Fields = []string{"bad"} }, func(e *Expression) { e.TypeArguments = []Type{TypeI64} },
	} {
		e := base
		e.Arguments = append([]Expression(nil), base.Arguments...)
		mutate(&e)
		if validateDynamicCollection(e) == nil {
			t.Fatal("invalid splice accepted", e)
		}
	}
	for _, element := range []Type{OwnedScalarType(TypeI64), DynamicArrayType(OwnedScalarType(TypeI64)), ArrayType(1, DynamicArrayType(OwnedScalarType(TypeI64)))} {
		e := base
		e.Arguments = append([]Expression(nil), base.Arguments...)
		e.Type = DynamicArrayType(element)
		e.Arguments[0].Type = e.Type
		e.Arguments[3].Type = element
		if validateDynamicCollection(e) == nil {
			t.Fatal("unsupported splice element", element)
		}
	}
}
