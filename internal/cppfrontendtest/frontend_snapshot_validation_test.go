package cppfrontendtest

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
)

func TestCPPFrontendSnapshotValidation(t *testing.T) {
	d := t.TempDir()
	src := filepath.Join(d, "source")
	if err := os.Mkdir(src, 0700); err != nil {
		t.Fatal(err)
	}
	write := func(path, text string) {
		t.Helper()
		if err := os.WriteFile(path, []byte(text), 0700); err != nil {
			t.Fatal(err)
		}
	}
	write(filepath.Join(src, "unit.cpp"), "unit")
	write(filepath.Join(src, "types.hpp"), "types")
	compiler := filepath.Join(d, "compiler")
	write(compiler, "compiler")
	write(filepath.Join(d, "frontend"), "binary")
	digest := func(path string) string {
		t.Helper()
		h, err := frontendFileDigest(path)
		if err != nil {
			t.Fatal(err)
		}
		return h
	}
	m := frontendSnapshot{Version: 1, Binary: digest(filepath.Join(d, "frontend")), Compiler: digest(compiler), Flags: []string{"-std=c++20", "-Wall", "-Wextra", "-Werror", "-O1", "-gdwarf-4"}, Sources: map[string]string{"unit.cpp": digest(filepath.Join(src, "unit.cpp")), "types.hpp": digest(filepath.Join(src, "types.hpp"))}}
	save := func(v frontendSnapshot) {
		t.Helper()
		b, err := json.Marshal(v)
		if err != nil {
			t.Fatal(err)
		}
		write(filepath.Join(d, "manifest.json"), string(b))
	}
	save(m)
	if got, err := readFrontendSnapshot(d, src, compiler); err != nil || got != filepath.Join(d, "frontend") {
		t.Fatal(got, err)
	}
	for _, change := range []func(frontendSnapshot) frontendSnapshot{
		func(v frontendSnapshot) frontendSnapshot { v.Version = 0; return v },
		func(v frontendSnapshot) frontendSnapshot { v.Binary = "wrong"; return v },
		func(v frontendSnapshot) frontendSnapshot { v.Compiler = "wrong"; return v },
		func(v frontendSnapshot) frontendSnapshot { v.Flags = []string{"-O2"}; return v },
		func(v frontendSnapshot) frontendSnapshot {
			v.Flags = append([]string(nil), v.Flags...)
			v.Flags[4] = "-O2"
			return v
		},
		func(v frontendSnapshot) frontendSnapshot {
			v.Sources = map[string]string{"unit.cpp": v.Sources["unit.cpp"]}
			return v
		},
	} {
		save(change(m))
		if _, err := readFrontendSnapshot(d, src, compiler); err == nil {
			t.Fatal("invalid snapshot accepted")
		}
	}
	save(m)
	for _, path := range []string{filepath.Join(src, "unit.cpp"), filepath.Join(src, "types.hpp"), compiler, filepath.Join(d, "frontend")} {
		b, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		write(path, "changed")
		if _, err := readFrontendSnapshot(d, src, compiler); err == nil {
			t.Fatal("stale snapshot accepted", path)
		}
		write(path, string(b))
	}
	write(filepath.Join(src, "extra.cpp"), "extra")
	if _, err := readFrontendSnapshot(d, src, compiler); err == nil {
		t.Fatal("new source inventory ignored")
	}
}
