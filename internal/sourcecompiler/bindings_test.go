package sourcecompiler

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestBindingPreludeCleanup(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("TMPDIR", dir)
	path := filepath.Join(dir, "catalog.json")
	data := `{"version":1,"libraries":[{"name":"demo","functions":[{"name":"Read","parameters":[],"result":"u32","contract":{"header":"demo.hpp","symbol":"demo::read","effects":"pure","noThrow":true,"safety":"trusted","trustReason":"Test declaration."}}]}]}`
	if e := os.WriteFile(path, []byte(data), 0600); e != nil {
		t.Fatal(e)
	}
	out, e := Generate(context.Background(), Options{Frontend: "nonexistent-cpp-frontend", Emit: "kir", CPPBindings: path}, strings.NewReader("function result():int64{return 0;}"))
	if e == nil || len(out) != 0 {
		t.Fatal("missing frontend accepted")
	}
	entries, e := os.ReadDir(dir)
	if e != nil || len(entries) != 1 {
		t.Fatalf("temporary prelude retained: %v %v", entries, e)
	}
	if e = os.WriteFile(path, []byte(`{"version":1,"libraries":[]}`), 0600); e != nil {
		t.Fatal(e)
	}
	_, e = Generate(context.Background(), Options{Frontend: "nonexistent-cpp-frontend", Emit: "kir", CPPBindings: path}, strings.NewReader(""))
	if e == nil || strings.Contains(e.Error(), "frontend failed") {
		t.Fatal("invalid catalog reached frontend")
	}
}
