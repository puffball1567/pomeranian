package kir

import (
	"strings"
	"testing"
)

func TestCPPNonnullBufferProfile(t *testing.T) {
	f := cppBorrowScalarFunction()
	f.CPPNonnull = "input"
	if err := validateCPPBorrowProfile(f); err != nil {
		t.Fatal(err)
	}
	if !(Module{Functions: []Function{f}}).NeedsSourceKoichiro() {
		t.Fatal("annotated wrapper did not require a source check")
	}
	f.koichiroBorrow = &cppBorrowProof{binding: cppBorrowBinding(f)}
	f.CPPNonnull = ""
	if validateCPPBorrowProof(f) == nil {
		t.Fatal("removing @nonnull retained the previous proof")
	}
	f.CPPNonnull = "bias"
	if err := validateCPPBorrowProfile(f); err == nil || !strings.Contains(err.Error(), "borrowed native pointer") {
		t.Fatalf("accepted @nonnull on a scalar parameter: %v", err)
	}
	f.CPPNonnull = "input"
	f.Parameters[0].Type = ArrayType(0, TypeI64)
	if err := validateCPPBorrowProfile(f); err == nil || !strings.Contains(err.Error(), "nonempty fixed buffer") {
		t.Fatalf("accepted @nonnull on an empty buffer: %v", err)
	}
}

func TestCPPNullableResultProfile(t *testing.T) {
	f := cppBorrowTestFunction()
	f.Result = pointerOptionType(TypeI64)
	f.ForeignCPP.ResultPassing = "optional-value-const-pointer-copy"
	f.ForeignCPP.ResultLifetime = "until-copy"
	f.CPPNullable = true
	f.Parameters[0].Type = ArrayType(0, TypeI64)
	if err := validateCPPBorrowProfile(f); err == nil || !strings.Contains(err.Error(), "@returns_into") {
		t.Fatalf("accepted @nullable without a checked returned pointer: %v", err)
	}
	f.CPPReturnsInto = "input"
	if err := validateCPPBorrowProfile(f); err != nil {
		t.Fatal(err)
	}
	_, body := cppReturnsIntoResult(f, "kir_target(nullptr, 0)")
	if !strings.Contains(body, "kir_target(nullptr, 0); // @nullable\n") ||
		!strings.Contains(body, "(void)kir_pointer;") {
		t.Fatalf("zero-length path lost the marker or native call:\n%s", body)
	}
}
