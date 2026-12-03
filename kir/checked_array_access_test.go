package kir

import (
	"bytes"
	"strings"
	"testing"
)

func TestCheckedFixedAccessContract(t *testing.T) {
	elements := []Type{TypeI8, TypeI16, TypeI32, TypeI64, TypeU8, TypeU16, TypeU32, TypeU64, TypeBool, TypeF32, TypeF64, TypeString, ArrayType(2, TypeString), DynamicArrayType(TypeString), RecordType([]RecordField{{"items", DynamicArrayType(TypeString)}}), FunctionType([]Type{TypeI64}, TypeI64)}
	for _, element := range elements {
		for _, n := range []uint64{0, 1, 4096} {
			for _, index := range []Type{TypeI8, TypeI16, TypeI32, TypeI64, TypeU8, TypeU16, TypeU32, TypeU64} {
				for _, write := range []bool{false, true} {
					source := ArrayType(n, element)
					e := Expression{Op: "array-read", Type: dynamicArrayResult(element), Arguments: []Expression{ownedVar("input", source), {Op: "constant", Type: index, Value: "0"}}}
					args := []string{"Input()", "Index()"}
					if write {
						e.Op = "array-write"
						e.Type = dynamicArrayResult(source)
						e.Arguments = append(e.Arguments, Expression{Type: element})
						args = append(args, "Replacement()")
					}
					if err := validateCheckedArrayAccess(Function{}, e); err != nil {
						t.Fatal(element, n, index, write, err)
					}
					code := emitCPPCheckedArrayAccess(e, args)
					if strings.Count(code, "Input()") != 1 || strings.Count(code, "Index()") != 1 || strings.Index(code, "Input()") > strings.Index(code, "Index()") || strings.Contains(code, "kir_trap") || needsCPPSequencing(e, map[string]bool{"Input": true, "Index": true}) {
						t.Fatal("checked staging", code)
					}
					if write && (strings.Count(code, "Replacement()") != 1 || strings.Index(code, "Index()") > strings.Index(code, "Replacement()")) {
						t.Fatal("replacement sequencing", code)
					}
					if n == 0 && strings.Contains(code, "[static_cast<std::size_t>") {
						t.Fatal("zero storage emitted an access", code)
					}
					for _, change := range []func(*Expression){
						func(e *Expression) { e.Name = "bad" }, func(e *Expression) { e.TypeArguments = []Type{element} }, func(e *Expression) { e.Arguments[0].Type = ArrayType(4097, element) }, func(e *Expression) { e.Arguments[0].Type = DynamicArrayType(element) }, func(e *Expression) { e.Arguments[1].Type = TypeBool }, func(e *Expression) { e.Type = element }, func(e *Expression) { e.Arguments = e.Arguments[:1] },
					} {
						bad := e
						bad.Arguments = append([]Expression(nil), e.Arguments...)
						change(&bad)
						if validateCheckedArrayAccess(Function{}, bad) == nil {
							t.Fatal("invalid checked access", element, n, index, write, bad)
						}
					}
				}
			}
		}
	}
	for _, element := range []Type{MapType(TypeString, OwnedScalarType(TypeI64)), OwnedScalarType(TypeI64), ScalarRefType(TypeI64), ChannelType(TypeI64), RecordType([]RecordField{{"owner", OwnedScalarType(TypeI64)}})} {
		e := Expression{Op: "array-read", Type: dynamicArrayResult(element), Arguments: []Expression{{Type: ArrayType(0, element)}, {Type: TypeI64}}}
		if validateCheckedArrayAccess(Function{}, e) == nil {
			t.Fatal("resource hidden in empty storage", element)
		}
	}
}
func TestCheckedFixedAccessGenericProofs(t *testing.T) {
	p, i := ParameterType("T"), ParameterType("I")
	for _, copyBound := range []string{"any", "comparable", "integer", "number", "floating"} {
		for _, indexBound := range []string{"any", "comparable", "integer", "signedInteger", "unsignedInteger", "number", "floating"} {
			f := Function{TypeParameters: []TypeParameter{{Name: "T", Constraint: copyBound}, {Name: "I", Constraint: indexBound}}}
			valid := copyBound != "any" && (indexBound == "integer" || indexBound == "signedInteger" || indexBound == "unsignedInteger")
			for _, element := range []Type{p, ArrayType(0, p), DynamicArrayType(p), RecordType([]RecordField{{"value", p}}), FunctionType([]Type{p}, p)} {
				e := Expression{Op: "array-read", Type: dynamicArrayResult(element), Arguments: []Expression{{Type: ArrayType(0, element)}, {Type: i}}}
				if err := validateCheckedArrayAccess(f, e); (err == nil) != valid {
					t.Fatal(copyBound, indexBound, element, err)
				}
			}
		}
	}
}
func TestCheckedFixedAccessTransport(t *testing.T) {
	p, i := ParameterType("T"), ParameterType("I")
	source := ArrayType(2, p)
	value := Expression{Op: "array-read", Type: dynamicArrayResult(p), Arguments: []Expression{ownedVar("input", source), ownedVar("index", i)}}
	m := genericFunctionValueModule()
	m.Functions = append(m.Functions, Function{Name: "Read", Symbol: "read_checked", TypeParameters: []TypeParameter{{Name: "T", Constraint: "comparable"}, {Name: "I", Constraint: "integer"}}, Parameters: []Value{{Name: "input", Type: source}, {Name: "index", Type: i}}, Result: value.Type, Body: []Statement{ownedReturn(value)}})
	data, _, err := Encode(m)
	if err != nil {
		t.Fatal(err)
	}
	decoded, err := Decode(data)
	if err != nil {
		t.Fatal(err)
	}
	again, _, err := Encode(decoded)
	if err != nil || !bytes.Equal(data, again) {
		t.Fatal("checked access transport", err)
	}
	code, err := EmitCPP(decoded)
	if err != nil || !strings.Contains(string(code), "kir_array_in_range(kir_checked_array") || strings.Contains(string(code), "#include <vector>") {
		t.Fatal("generic fixed emission acquired hosted storage", err)
	}
}
