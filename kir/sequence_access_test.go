package kir

import (
	"strings"
	"testing"
)

func TestSequenceAccessContracts(t *testing.T) {
	payload := RecordType([]RecordField{{"name", TypeString}, {"values", DynamicArrayType(TypeI64)}})
	for _, source := range []Type{TypeString, ArrayType(0, TypeI64), ArrayType(3, TypeString), DynamicArrayType(TypeBool), DynamicArrayType(payload), ArrayType(2, FunctionType([]Type{TypeI64}, TypeVoid))} {
		element := TypeU8
		if source != TypeString {
			_, element, _ = ArrayInfo(source)
			if element == "" {
				element, _ = DynamicArrayInfo(source)
			}
		}
		for _, index := range []Type{TypeI8, TypeI16, TypeI32, TypeI64, TypeU8, TypeU16, TypeU32, TypeU64} {
			e := Expression{Op: "sequence-at", Type: dynamicArrayResult(element), Arguments: []Expression{ownedVar("input", source), ownedVar("index", index)}}
			f := Function{Name: "Read", Symbol: "read_value", Parameters: []Value{{Name: "input", Type: source}, {Name: "index", Type: index}}, Result: e.Type, Body: []Statement{ownedReturn(e)}}
			if err := validateSequenceAccess(f, e); err != nil {
				t.Fatal(source, index, err)
			}
			m := testRecordModule()
			m.Memory = MemoryHosted
			m.Functions[0].Body = []Statement{ownedReturn(Expression{Op: "constant", Type: TypeI64, Value: "42"})}
			m.Functions = append(m.Functions, f)
			data, _, err := Encode(m)
			if err != nil {
				t.Fatal(err)
			}
			m, err = Decode(data)
			if err != nil {
				t.Fatal(err)
			}
			if _, err := EmitCPP(m); err != nil {
				t.Fatal(err)
			}
			for _, change := range []func(*Expression){
				func(e *Expression) { e.Name = "extra" }, func(e *Expression) { e.Target = "extra" }, func(e *Expression) { e.Operator = "+" }, func(e *Expression) { e.Intrinsic = "extra" },
				func(e *Expression) { e.Value = "extra" }, func(e *Expression) { e.Fields = []string{"value"} }, func(e *Expression) { e.TypeArguments = []Type{source} },
				func(e *Expression) { e.Type = TypeBool }, func(e *Expression) { e.Arguments = nil },
				func(e *Expression) {
					e.Arguments = append([]Expression{}, e.Arguments...)
					e.Arguments[1].Type = TypeF64
				},
			} {
				bad := e
				change(&bad)
				if validateSequenceAccess(f, bad) == nil {
					t.Fatal("malformed access accepted", bad)
				}
			}
			read := e
			read.Op = "sequence-read"
			if err := validateSequenceAccess(f, read); (err == nil) != (source == TypeString) {
				t.Fatal("byte-only read contract", source, err)
			}
		}
	}
	typeParam, indexParam := Type("parameter:T"), Type("parameter:I")
	f := Function{TypeParameters: []TypeParameter{{Name: "T", Constraint: "comparable"}, {Name: "I", Constraint: "integer"}}}
	e := Expression{Op: "sequence-at", Type: dynamicArrayResult(typeParam), Arguments: []Expression{ownedVar("input", DynamicArrayType(typeParam)), ownedVar("index", indexParam)}}
	if err := validateSequenceAccess(f, e); err != nil {
		t.Fatal(err)
	}
	f.TypeParameters[0].Constraint = ""
	if validateSequenceAccess(f, e) == nil {
		t.Fatal("unconstrained copy accepted")
	}
}

func TestSequenceAccessStaging(t *testing.T) {
	for _, source := range []Type{TypeString, ArrayType(3, TypeI64), DynamicArrayType(TypeString)} {
		e := Expression{Op: "sequence-at", Type: dynamicArrayResult(TypeI64), Arguments: []Expression{ownedVar("input", source), {Op: "constant", Type: TypeI64, Value: "-1"}}}
		if code := emitCPPSequenceAccess(e, []string{"input", "-1"}); !strings.Contains(code, "const auto& kir_sequence = input;") {
			t.Fatal(code)
		}
		for _, effect := range []string{"call", "indirect-call", "optional-call", "future-operation"} {
			e.Arguments[1].Op = effect
			code := emitCPPSequenceAccess(e, []string{"input", "Index()"})
			if !strings.Contains(code, "const auto kir_sequence = input;") || strings.Count(code, "Index()") != 1 {
				t.Fatal("missing snapshot/single evaluation", code)
			}
			if needsCPPSequencing(e, map[string]bool{}) {
				t.Fatal("access staged twice")
			}
		}
	}
}
