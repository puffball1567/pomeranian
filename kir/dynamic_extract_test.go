package kir

import (
	"bytes"
	"strings"
	"testing"
)

func TestDynamicExtractValidationAndEmission(t *testing.T) {
	profiles := 0
	for _, element := range []Type{TypeBool, TypeI8, TypeI16, TypeI32, TypeI64, TypeU8, TypeU16, TypeU32, TypeU64, TypeF32, TypeF64, TypeString, ParameterType("T")} {
		for _, op := range []string{"dynamic-pop", "dynamic-shift", "dynamic-remove"} {
			indices := []Type{TypeI64}
			if op == "dynamic-remove" {
				indices = ownedTestTypes[1:]
			}
			for _, indexType := range indices {
				typ := DynamicArrayType(element)
				e := Expression{Op: op, Type: dynamicExtractResult(element), Arguments: []Expression{ownedVar("xs", typ)}}
				params := []Value{{Name: "xs", Type: typ}}
				if op == "dynamic-remove" {
					e.Arguments = append(e.Arguments, ownedVar("index", indexType))
					params = append(params, Value{Name: "index", Type: indexType})
				}
				f := Function{Name: "Extract", Symbol: "extract", Parameters: params, Result: e.Type, Body: []Statement{voidDiscard(e), ownedReturn(e)}}
				if element == ParameterType("T") {
					f.TypeParameters = []TypeParameter{{Name: "T", Constraint: "comparable"}}
				}
				m := Module{Version: Version, Name: "extract", Memory: MemoryHosted, Entry: "entry", Functions: []Function{f, {Name: "Entry", Symbol: "entry", ExportC: true, Result: TypeI64, Body: []Statement{ownedReturn(Expression{Op: "constant", Type: TypeI64, Value: "0"})}}}}
				data, _, err := Encode(m)
				if err != nil {
					t.Fatal(element, op, indexType, err)
				}
				decoded, err := Decode(data)
				if err != nil {
					t.Fatal(err)
				}
				again, _, err := Encode(decoded)
				if err != nil || !bytes.Equal(data, again) {
					t.Fatal("unstable extraction transport", err)
				}
				if _, err = EmitCPP(decoded); err != nil {
					t.Fatal(err)
				}
				if _, err = EmitGo(decoded, "extract"); err == nil {
					t.Fatal("dynamic storage escaped to retained Go")
				}
				decoded.Memory = ""
				if Validate(decoded) == nil {
					t.Fatal("extraction escaped hosted profile")
				}
				args := []string{"input()"}
				if op == "dynamic-remove" {
					args = append(args, "index()")
				}
				code := emitCPPDynamicArray(e, args)
				item := "kir_extract_out.F1[kir_extract_index]"
				if element == TypeString {
					item = "std::move(" + item + ")"
				}
				if strings.Count(code, "input()") != 1 || strings.Contains(code, "kir_trap") ||
					!strings.Contains(code, "auto kir_dynamic_arg0 = input();") || strings.Contains(code, "const auto& kir_dynamic_arg0") ||
					!strings.Contains(code, "kir_extract_out.F1 = std::move(kir_dynamic_arg0)") ||
					!strings.Contains(code, "kir_extract_out.F2 = "+item+";") {
					t.Fatal("incorrect owning remainder or element transfer", code)
				}
				if op == "dynamic-remove" && (strings.Count(code, "index()") != 1 || strings.Index(code, "input()") > strings.Index(code, "index()")) {
					t.Fatal("lost ordered single evaluation", code)
				}
				profiles++
			}
		}
	}
	t.Logf("%d signatures: twelve concrete families plus constrained Array<T>; pop/shift and eight remove-index widths", profiles)
}

func TestDynamicExtractRejections(t *testing.T) {
	base := Expression{Op: "dynamic-remove", Type: dynamicExtractResult(TypeI64), Arguments: []Expression{ownedVar("xs", DynamicArrayType(TypeI64)), ownedVar("i", TypeI64)}}
	for _, mutate := range []func(*Expression){
		func(e *Expression) { e.Arguments = nil }, func(e *Expression) { e.Arguments = e.Arguments[:1] }, func(e *Expression) { e.Arguments = append(e.Arguments, e.Arguments[1]) },
		func(e *Expression) { e.Arguments[0].Type = ArrayType(2, TypeI64) }, func(e *Expression) { e.Arguments[1].Type = TypeBool }, func(e *Expression) { e.Arguments[1].Type = TypeF64 }, func(e *Expression) { e.Arguments[1].Type = ParameterType("I") },
		func(e *Expression) { e.Type = dynamicExtractResult(TypeU64) }, func(e *Expression) { e.Type = dynamicArrayResult(TypeI64) },
		func(e *Expression) { e.Name = "bad" }, func(e *Expression) { e.Target = "bad" }, func(e *Expression) { e.Value = "bad" }, func(e *Expression) { e.Operator = "bad" }, func(e *Expression) { e.Intrinsic = "bad" }, func(e *Expression) { e.Fields = []string{"ok"} }, func(e *Expression) { e.TypeArguments = []Type{TypeI64} },
	} {
		e := base
		e.Arguments = append([]Expression(nil), base.Arguments...)
		mutate(&e)
		if validateDynamicCollection(e) == nil {
			t.Fatal("invalid extraction accepted", e)
		}
	}
	for _, op := range []string{"dynamic-pop", "dynamic-shift"} {
		e := base
		e.Op = op
		if validateDynamicCollection(e) == nil {
			t.Fatal("extra extraction index accepted", op)
		}
	}
	for _, element := range []Type{OwnedScalarType(TypeI64), DynamicArrayType(OwnedScalarType(TypeI64)), ArrayType(1, DynamicArrayType(OwnedScalarType(TypeI64)))} {
		e := base
		e.Arguments = append([]Expression(nil), base.Arguments...)
		e.Arguments[0].Type = DynamicArrayType(element)
		e.Type = dynamicExtractResult(element)
		if validateDynamicCollection(e) == nil {
			t.Fatal("unsupported extraction element", element)
		}
	}
}
