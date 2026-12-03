package kir

import (
	"strings"
	"testing"
)

func TestArrayZipValidation(t *testing.T) {
	numbers := DynamicArrayType(TypeI64)
	flags := ArrayType(3, TypeBool)
	pair := pairTupleType(TypeI64, TypeBool)
	pairs := DynamicArrayType(pair)
	for _, e := range []Expression{
		{Op: "array-zip", Type: pairs, Arguments: []Expression{ownedVar("numbers", numbers), ownedVar("flags", flags)}},
		{Op: "array-zip-exact", Type: dynamicArrayResult(pairs), Arguments: []Expression{ownedVar("numbers", numbers), ownedVar("flags", flags)}},
		{Op: "array-unzip", Type: unzipResult(TypeI64, TypeBool), Arguments: []Expression{ownedVar("pairs", pairs)}},
		{Op: "array-unzip", Type: unzipResult(TypeI64, TypeBool), Arguments: []Expression{ownedVar("pairs", ArrayType(0, pair))}},
	} {
		if err := validateArrayZip(Function{}, e); err != nil {
			t.Fatal(e.Op, err)
		}
		for _, change := range []func(*Expression){
			func(e *Expression) { e.Arguments = e.Arguments[:0] },
			func(e *Expression) { e.Arguments[0].Type = TypeString },
			func(e *Expression) { e.Arguments[0].Type = DynamicArrayType(OwnedScalarType(TypeI64)) },
			func(e *Expression) { e.Type = numbers },
			func(e *Expression) { e.TypeArguments = []Type{TypeI64} },
		} {
			bad := e
			bad.Arguments = append([]Expression(nil), e.Arguments...)
			change(&bad)
			if validateArrayZip(Function{}, bad) == nil {
				t.Fatal("accepted invalid zip operation", bad)
			}
		}
	}
	ordinary := DynamicArrayType(RecordType([]RecordField{{"left", TypeI64}, {"right", TypeBool}}))
	e := Expression{Op: "array-unzip", Type: unzipResult(TypeI64, TypeBool), Arguments: []Expression{ownedVar("values", ordinary)}}
	if validateArrayZip(Function{}, e) == nil {
		t.Fatal("accepted a named record as a positional pair")
	}
}

func TestArrayZipEmission(t *testing.T) {
	array := DynamicArrayType(TypeString)
	pairs := DynamicArrayType(pairTupleType(TypeString, TypeString))
	zip := Expression{Op: "array-zip", Type: pairs, Arguments: []Expression{
		ownedVar("left", array), ownedVar("right", array),
	}}
	code := emitCPPArrayZip(zip, []string{"left", "right"})
	if !strings.Contains(code, "const auto& kir_zip_left = left; const auto& kir_zip_right = right;") ||
		!strings.Contains(code, "std::min(kir_zip_left.size(), kir_zip_right.size())") ||
		strings.Contains(code, "std::move(*kir_zip") {
		t.Fatal("stable zip should borrow both inputs and use the shorter length", code)
	}
	zip.Op = "array-zip-exact"
	zip.Type = dynamicArrayResult(pairs)
	zip.Arguments[1] = Expression{Op: "call", Type: array, Target: "obtain"}
	code = emitCPPArrayZip(zip, []string{"left", "obtain()"})
	offset := 0
	for _, token := range []string{
		"auto kir_zip_left = left;", "auto kir_zip_right = obtain();",
		"kir_zip_left.size() != kir_zip_right.size()", "kir_zip_count > kir_zip_pairs.max_size()",
		"kir_zip_pairs.reserve(", "std::move(*kir_zip_l)", "std::move(*kir_zip_r)",
	} {
		i := strings.Index(code[offset:], token)
		if i < 0 || strings.Count(code, token) != 1 {
			t.Fatal("missing or misordered zip operation", token, code)
		}
		offset += i + len(token)
	}
	unzip := Expression{Op: "array-unzip", Type: unzipResult(TypeString, TypeString), Arguments: []Expression{
		{Op: "call", Type: pairs, Target: "obtain_pairs"},
	}}
	code = emitCPPArrayZip(unzip, []string{"obtain_pairs()"})
	if strings.Count(code, "obtain_pairs()") != 1 ||
		!strings.Contains(code, "push_back(std::move(kir_zip_pair.F0))") ||
		!strings.Contains(code, "push_back(std::move(kir_zip_pair.F1))") {
		t.Fatal("unzip should transfer both fields of a private input", code)
	}
}
