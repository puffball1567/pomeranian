package kir

import (
	"strings"
	"testing"
)

func TestLibraryCABIContract(t *testing.T) {
	m := scalarLibrary()
	m.Functions[0].ExportC = true
	m.Functions[0].ExportSymbol = "answer"
	a, err := EmitLibrary(m, BackendCPP, "api")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(a.Source), `extern "C" std::int64_t answer() noexcept`) || !strings.Contains(string(a.Header), "namespace api") {
		t.Fatal("missing dual exports")
	}
	h, err := EmitCABIHeader(m)
	if err != nil || !strings.Contains(string(h), "int64_t answer(void)") {
		t.Fatalf("header: %v %s", err, h)
	}
	if _, err := EmitLibrary(m, BackendGo, "api"); err == nil {
		t.Fatal("Go accepted C ABI library")
	}
	if _, err := EmitLibrary(m, BackendCPP, "answer"); err == nil {
		t.Fatal("namespace collision")
	}
	m.Functions[0].ExportSymbol = "hidden"
	if Validate(m) == nil {
		t.Fatal("unlisted export")
	}
	for _, name := range []string{"main", "std", "kir_private", "source_fn_0", "_reserved"} {
		m.Functions[0].ExportSymbol = name
		m.Exports[0].Name = name
		if Validate(m) == nil {
			t.Fatalf("reserved %s", name)
		}
	}
}
