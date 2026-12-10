package kir

import (
	"context"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

func cppBorrowScalarFunction() Function {
	f := cppBorrowTestFunction()
	f.ForeignCPP.Symbol = "checked_borrow_weighted"
	f.Parameters = append(f.Parameters, Value{Name: "scale", Type: TypeI64, Ownership: OwnershipValue}, Value{Name: "negative", Type: TypeBool, Ownership: OwnershipValue}, Value{Name: "bias", Type: TypeI64, Ownership: OwnershipValue})
	f.ForeignCPP.ParameterPassing = []string{"const-buffer", "value", "value", "value"}
	f.ForeignCPP.NativeArgumentOrder = []int{4, 0, 1, 2, 3}
	return f
}

func TestCPPBorrowScalarArgumentsProfile(t *testing.T) {
	f := cppBorrowScalarFunction()
	if err := validateCPPBorrowProfile(f); err != nil {
		t.Fatal(err)
	}
	want := []string{"std::int64_t", "const std::int64_t*", "std::size_t", "std::int64_t", "bool"}
	if got := cppBorrowNativeTypes(f); !reflect.DeepEqual(got, want) {
		t.Fatalf("native signature: got %v want %v", got, want)
	}
	// Both scalar identity and expanded-argument order are part of the proof.
	f.koichiroBorrow = &cppBorrowProof{binding: cppBorrowBinding(f)}
	if err := validateCPPBorrowProof(f); err != nil {
		t.Fatal(err)
	}
	for _, change := range []func(*Function){
		func(f *Function) { f.Parameters[1].Type = TypeU64 },
		func(f *Function) { f.ForeignCPP.NativeArgumentOrder = []int{0, 1, 2, 3, 4} },
	} {
		copy := f
		copy.Parameters = append([]Value(nil), f.Parameters...)
		x := *f.ForeignCPP
		copy.ForeignCPP = &x
		change(&copy)
		if validateCPPBorrowProof(copy) == nil {
			t.Fatal("changed scalar/order reused an earlier proof")
		}
	}
	floating := cppBorrowScalarFunction()
	floating.Parameters[1].Type = TypeF64
	if err := validateCPPBorrowProfile(floating); err != nil {
		t.Fatal("supported floating scalar borrow profile", err)
	}
	for name, change := range map[string]func(*Function){
		"no buffer": func(f *Function) { f.Parameters[0].Type = TypeI64; f.ForeignCPP.ParameterPassing[0] = "value" },
		"two buffers": func(f *Function) {
			f.Parameters[1].Type = ArrayType(2, TypeI64)
			f.ForeignCPP.ParameterPassing[1] = "const-buffer"
		},
		"value array":     func(f *Function) { f.Parameters[1].Type = ArrayType(2, TypeI64) },
		"string value":    func(f *Function) { f.Parameters[1].Type = TypeString },
		"reference value": func(f *Function) { f.ForeignCPP.ParameterPassing[1] = "const-ref" },
		"bad arity":       func(f *Function) { f.ForeignCPP.ParameterPassing = []string{"const-buffer"} },
		"duplicate order": func(f *Function) { f.ForeignCPP.NativeArgumentOrder = []int{0, 0, 2, 3, 4} },
		"short order":     func(f *Function) { f.ForeignCPP.NativeArgumentOrder = []int{0, 1, 2, 3} },
		"out of range":    func(f *Function) { f.ForeignCPP.NativeArgumentOrder = []int{0, 1, 2, 3, 5} },
	} {
		t.Run(name, func(t *testing.T) {
			bad := cppBorrowScalarFunction()
			change(&bad)
			if validateCPPBorrowProfile(bad) == nil {
				t.Fatal("unsupported borrow profile accepted")
			}
		})
	}
}

func TestCPPBorrowScalarArgumentsActualVerifier(t *testing.T) {
	tool := os.Getenv("KIR_KOICHIRO")
	if tool == "" {
		t.Skip("explicit Koichiro executable required")
	}
	header, err := os.ReadFile("../internal/cppfrontendtest/testdata/verified_scalar_borrow.hpp")
	if err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	path := filepath.Join(dir, "checked.hpp")
	if err := os.WriteFile(path, header, 0600); err != nil {
		t.Fatal(err)
	}
	f := cppBorrowScalarFunction()
	m := Module{Version: Version, Name: "scalarBorrow", Memory: MemoryHosted, Entry: "entry", Functions: []Function{f, {Name: "Entry", Symbol: "entry", ExportC: true, Result: TypeI64, Body: []Statement{ownedReturn(Expression{Op: "constant", Type: TypeI64, Value: "1"})}}}}
	o := CPPVerificationOptions{Koichiro: tool, IncludeRoot: dir}
	checked, err := VerifyCPPImports(context.Background(), m, o)
	if err != nil {
		t.Fatal(err)
	}
	e, err := CPPImportEvidence(checked)
	if err != nil || len(e) != 1 || e[0].MemoryFunctions != 2 || e[0].VerifiedFunctions != 2 {
		t.Fatal("missing actual verification", e, err)
	}
	for name, replacement := range map[string][2]string{
		"scalar width":   {"std::int64_t scale", "std::int32_t scale"},
		"count width":    {"std::size_t count", "unsigned short count"},
		"throwing":       {"bool negative) noexcept", "bool negative)"},
		"missing borrow": {"// @borrows(input)", ""},
	} {
		t.Run(name, func(t *testing.T) {
			bad := strings.Replace(string(header), replacement[0], replacement[1], 1)
			if err := os.WriteFile(path, []byte(bad), 0600); err != nil {
				t.Fatal(err)
			}
			if _, err := VerifyCPPImports(context.Background(), checked, o); err == nil {
				t.Fatal("invalid scalar contract reused a previous successful check")
			}
		})
	}
	if err := os.WriteFile(path, header, 0600); err != nil {
		t.Fatal(err)
	}
	m.Functions[0].ForeignCPP.NativeArgumentOrder = []int{0, 1, 2, 3, 4}
	if _, err := VerifyCPPImports(context.Background(), m, o); err == nil {
		t.Fatal("wrong native argument placement accepted")
	}
	t.Log("two real memory implementations verified; scalar width, count, noexcept, borrow and argument-order controls rejected before execution")
}
