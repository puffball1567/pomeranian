package kir

import (
	"bytes"
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestNativeEnumLaterHeaderOrdering(t *testing.T) {
	m := nativeEnumModule(TypeU8)
	m.Functions = append(m.Functions, Function{Name: "Other", Symbol: "other", Result: TypeU8, ForeignCPP: &ForeignCPP{Header: "later.hpp", Symbol: "other_value", Effects: "pure", NoThrow: true, Safety: "trusted", TrustReason: "Reviewed scalar fixture."}})
	cpp, err := EmitCPP(m)
	if err != nil {
		t.Fatal(err)
	}
	if bytes.Index(cpp, []byte(`#include "later.hpp"`)) > bytes.Index(cpp, []byte("template<class T> inline constexpr bool kir_enum_builtin_comparisons")) {
		t.Fatal("later native header escaped the enum comparison guard")
	}
}

func TestNativeEnumFrozenHeader(t *testing.T) {
	checker := os.Getenv("KIR_KOICHIRO")
	if checker == "" {
		t.Skip("explicit checker required")
	}
	header, err := os.ReadFile("../internal/cppfrontendtest/testdata/verified_scalar_borrow.hpp")
	if err != nil {
		t.Fatal(err)
	}
	d := t.TempDir()
	path := filepath.Join(d, "checked.hpp")
	if err = os.WriteFile(path, header, 0600); err != nil {
		t.Fatal(err)
	}
	f := cppBorrowScalarFunction()
	f.RequireKoichiro = true
	// The leaf header already provides std::byte through <cstddef>. It retains
	// the verifier's inline-function-only profile without introducing declarations.
	typ := NativeEnumType("checked.hpp", "std::byte", TypeU8)
	m := Module{Version: Version, Name: "enum_freeze", Memory: MemoryHosted, Entry: "entry", Functions: []Function{f,
		{Name: "Keep", Symbol: "keep", Parameters: []Value{{Name: "mode", Type: typ}}, Result: typ, Body: []Statement{ownedReturn(ownedVar("mode", typ))}},
		{Name: "Entry", Symbol: "entry", ExportC: true, Result: TypeI64, Body: []Statement{ownedReturn(Expression{Op: "constant", Type: TypeI64, Value: "42"})}},
	}}
	checked, err := VerifyCPPImports(context.Background(), m, CPPVerificationOptions{Koichiro: checker, IncludeRoot: d})
	if err != nil {
		t.Fatal(err)
	}
	snapshot := checked.Functions[0].koichiroBorrow.snapshot
	if snapshot == "" {
		t.Fatal("verifier did not retain its header snapshot")
	}
	if err = os.WriteFile(path, []byte("#error mutable header must not replace the frozen verified snapshot\n"), 0600); err != nil {
		t.Fatal(err)
	}
	cpp, err := EmitCPP(checked)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(cpp), `#include "checked.hpp"`) || !bytes.Contains(cpp, []byte(snapshot)) {
		t.Fatal("enum include bypassed the verified header snapshot")
	}
}
