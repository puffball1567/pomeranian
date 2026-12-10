package kir

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestCPPBorrowActualVerifier(t *testing.T) {
	tool := os.Getenv("KIR_KOICHIRO")
	if tool == "" {
		t.Skip("explicit Koichiro executable required")
	}
	dir := t.TempDir()
	scratch := filepath.Join(dir, "scratch")
	if err := os.Mkdir(scratch, 0700); err != nil {
		t.Fatal(err)
	}
	t.Setenv("TMPDIR", scratch)
	header, err := os.ReadFile("../internal/cppfrontendtest/testdata/verified_borrow.hpp")
	if err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(dir, "checked.hpp")
	if err = os.WriteFile(path, header, 0600); err != nil {
		t.Fatal(err)
	}
	// A binding directory is not a system-header search path for verification.
	if err = os.WriteFile(filepath.Join(dir, "cstdint"), []byte("#error shadow system header\n"), 0600); err != nil {
		t.Fatal(err)
	}
	f := cppBorrowTestFunction()
	f.ForeignCPP.Symbol = "checked_borrow_sum"
	m := Module{Version: Version, Name: "borrow", Memory: MemoryHosted, Entry: "entry", Functions: []Function{f, {Name: "Entry", Symbol: "entry", ExportC: true, Result: TypeI64, Body: []Statement{ownedReturn(Expression{Op: "constant", Type: TypeI64, Value: "1"})}}}}
	o := CPPVerificationOptions{Koichiro: tool, IncludeRoot: dir}
	checked, err := VerifyCPPImports(context.Background(), m, o)
	if err != nil {
		t.Fatal(err)
	}
	if _, err = EmitCPP(checked); err != nil {
		t.Fatal(err)
	}
	evidence, err := CPPImportEvidence(checked)
	if err != nil || len(evidence) != 1 || len(evidence[0].HeaderSHA256) != 64 || len(evidence[0].KoichiroSHA256) != 64 {
		t.Fatal("missing evidence", err)
	}
	if evidence[0].MemoryFunctions != 2 || evidence[0].VerifiedFunctions != 2 {
		t.Fatal("empty/incomplete verification coverage", evidence)
	}
	t.Logf("actual native header coverage: memoryFunctions=%d verified=%d", evidence[0].MemoryFunctions, evidence[0].VerifiedFunctions)
	data, _, err := Encode(checked)
	if err != nil {
		t.Fatal(err)
	}
	if _, err = Decode(data); err == nil {
		t.Fatal("JSON replay acquired verification authority")
	}
	var decoded Module
	if err = json.Unmarshal(data, &decoded); err != nil {
		t.Fatal(err)
	}
	if _, err = VerifyCPPImports(context.Background(), decoded, o); err != nil {
		t.Fatal("fresh verification rejected round trip", err)
	}
	for _, bad := range []string{
		strings.Replace(string(header), "// @koichiro", "", 1),
		strings.Replace(string(header), "// @borrows(input)", "", 1),
		strings.Replace(string(header), "checked_borrow_sum(const std::int64_t* input, std::size_t count) noexcept", "checked_borrow_sum(const std::int64_t* input, std::size_t count)", 1),
		strings.Replace(string(header), "const std::int64_t* input, std::size_t count", "const std::int64_t* input, unsigned short count", 1),
	} {
		if err = os.WriteFile(path, []byte(bad), 0600); err != nil {
			t.Fatal(err)
		}
		if _, err = VerifyCPPImports(context.Background(), checked, o); err == nil {
			t.Fatal("changed/unverified header reused old success")
		}
	}
	entries, err := os.ReadDir(scratch)
	if err != nil || len(entries) != 0 {
		t.Fatal("verification scratch retained", err, entries)
	}
}
