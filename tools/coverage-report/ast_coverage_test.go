package main

import (
	"os"
	"path/filepath"
	"testing"
)

func TestResolveProfileFileInRenamedCheckout(t *testing.T) {
	root := filepath.Join(t.TempDir(), "pomeranian")
	path := filepath.Join(root, "internal", "source.go")
	if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "go.mod"), []byte("module example.com/compiler\n"), 0644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte("package internal\n"), 0644); err != nil {
		t.Fatal(err)
	}
	for _, profileName := range []string{"example.com/compiler/internal/source.go", "internal/source.go"} {
		got, err := resolveProfileFile(root, profileName)
		if err != nil || got != path {
			t.Fatalf("resolve %s = %q, %v", profileName, got, err)
		}
	}
	if _, err := resolveProfileFile(root, "example.com/other/internal/source.go"); err == nil {
		t.Fatal("accepted coverage from a different module")
	}
}
