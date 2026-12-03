package main

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"
)

func TestAuditArguments(t *testing.T) {
	for _, args := range [][]string{
		{}, {"object.o"}, {"-machine", "EM_X86_64", "object.o"},
		{"-entry", "kernel_entry", "object.o"},
		{"-machine", "EM_X86_64", "-entry", "kernel_entry"},
		{"-machine", "EM_X86_64", "-entry", "kernel_entry", "-stack-usage", "core.su", "object.o"},
		{"-machine", "EM_X86_64", "-entry", "kernel_entry", "-max-stack-frame-bytes", "32", "object.o"},
		{"-unknown"},
	} {
		var stdout, stderr bytes.Buffer
		if err := run(args, &stdout, &stderr); err == nil || stdout.Len() != 0 {
			t.Fatalf("accepted invalid arguments %v", args)
		}
	}
	path := filepath.Join(t.TempDir(), "not-elf.o")
	if err := os.WriteFile(path, []byte("not ELF"), 0600); err != nil {
		t.Fatal(err)
	}
	var stdout, stderr bytes.Buffer
	if err := run([]string{"-machine", "EM_X86_64", "-entry", "kernel_entry", path}, &stdout, &stderr); err == nil || stdout.Len() != 0 {
		t.Fatal("accepted a non-ELF object")
	}
}
