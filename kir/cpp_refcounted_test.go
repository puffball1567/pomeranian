package kir

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestCPPRefcountedRequiresMatchingNativeEvidence(t *testing.T) {
	tool := os.Getenv("KIR_KOICHIRO")
	if tool == "" {
		t.Skip("explicit Koichiro executable required")
	}
	data, err := os.ReadFile("../examples/koichiro-checks/native-refcounted/adapter.hpp")
	if err != nil {
		t.Fatal(err)
	}
	f := cppBorrowTestFunction()
	f.ForeignCPP.Header, f.ForeignCPP.Symbol = "adapter.hpp", "read_shared"
	f.Parameters[0].Type, f.Result = ArrayType(2, TypeU64), TypeU64
	f.CPPCountedBy = &CPPCountedBy{Pointer: "input", Count: "count"}
	f.CPPRefcounted = &CPPRefcountContract{"NativeBuffer", "refs", "retain_buffer", "release_buffer", "destroy_buffer"}
	module := Module{Version: Version, Name: "reference_count", Memory: MemoryHosted, Entry: "entry", Functions: []Function{
		f, {Name: "Entry", Symbol: "entry", ExportC: true, Result: TypeI64,
			Body: []Statement{ownedReturn(Expression{Op: "constant", Type: TypeI64, Value: "1"})}},
	}}
	root := t.TempDir()
	header := filepath.Join(root, f.ForeignCPP.Header)
	options := CPPVerificationOptions{Koichiro: tool, IncludeRoot: root}
	if err := os.WriteFile(header, data, 0600); err != nil {
		t.Fatal(err)
	}
	checked, err := VerifyCPPImports(context.Background(), module, options)
	if err != nil {
		t.Fatal(err)
	}
	evidence, err := CPPImportEvidence(checked)
	if err != nil || len(evidence) != 1 || evidence[0].Refcounted == nil ||
		*evidence[0].Refcounted != *f.CPPRefcounted || evidence[0].SnapshotSHA256 == "" || !checked.NeedsSourceKoichiro() {
		t.Fatalf("reference-count obligation lost: %+v, %v", evidence, err)
	}
	evidence[0].Refcounted.Count = "changed"
	again, err := CPPImportEvidence(checked)
	if err != nil || again[0].Refcounted.Count != "refs" {
		t.Fatalf("evidence modification affected the proof: %+v, %v", again, err)
	}
	bound := checked.Functions[0]
	bound.CPPRefcounted = evidence[0].Refcounted
	if validateCPPBorrowProof(bound) == nil {
		t.Fatal("prior verification authorized an altered counter")
	}

	for _, tc := range []struct{ name, from, to, diagnostic string }{
		{"leaked borrowed share", "    release_buffer(buffer);\n    return 0;", "    return 0;", "COUNT_LEAK"},
		{"counter not incremented", "++buffer->refs;", "(void)buffer;", "COUNT_RETAIN_MISMATCH"},
		{"boolean counter", "std::uint32_t refs;", "bool refs;", "integer counter refs"},
		{"globally stored pointer", "inline void retain_buffer", "NativeBuffer* stored;\ninline void retain_buffer", "not global storage"},
		{"duplicate native directive", "struct NativeBuffer", "// @refcounted NativeBuffer { count: refs }\nstruct NativeBuffer", "declare @refcounted at the Pomeranian import"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			variant := strings.Replace(string(data), tc.from, tc.to, 1)
			if variant == string(data) {
				t.Fatal("control did not change the adapter")
			}
			if err := os.WriteFile(header, []byte(variant), 0600); err != nil {
				t.Fatal(err)
			}
			if _, err := VerifyCPPImports(context.Background(), module, options); err == nil || !strings.Contains(err.Error(), tc.diagnostic) {
				t.Fatalf("expected %s, got %v", tc.diagnostic, err)
			}
		})
	}
}
