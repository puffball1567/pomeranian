package bundle

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func validManifest() Manifest {
	h := strings.Repeat("a", 64)
	return Manifest{Schema: 1, Product: "Pomeranian", Version: "0.1.0-dev", Host: "linux/amd64", FrontendFlags: []string{"-std=c++20"}, SourceFiles: map[string]string{"go.mod": h}, Artifacts: map[string]string{"pomec": h, "pomeranian-bindings": h, "pomeranian-frontend": h}, Tools: map[string]string{"go": h, "koichiro": h, "cxx": h}, KoichiroSummary: "checked"}
}

func TestCompilerArtifactNames(t *testing.T) {
	for _, name := range []string{"pomec", "pomeranian"} {
		m := validManifest()
		digest := m.Artifacts["pomec"]
		delete(m.Artifacts, "pomec")
		m.Artifacts[name] = digest
		data, err := json.Marshal(m)
		if err != nil {
			t.Fatal(err)
		}
		parsed, err := Decode(data)
		if err != nil || parsed.CompilerName() != name {
			t.Fatal("compiler identity changed", name, err)
		}
	}
	m := validManifest()
	m.Artifacts["pomeranian"] = m.Artifacts["pomec"]
	if err := m.Validate(); err == nil {
		t.Fatal("mixed compiler artifact identities accepted")
	}
	delete(m.Artifacts, "pomeranian-bindings")
	if err := m.Validate(); err == nil {
		t.Fatal("legacy alias substituted for required sibling")
	}
}
func TestManifestRejectsUnsafeOrIncompleteIdentity(t *testing.T) {
	for _, change := range []func(*Manifest){func(m *Manifest) { m.Version = "../outside" }, func(m *Manifest) { m.Version = "" }, func(m *Manifest) { m.Product = "other" }, func(m *Manifest) { m.Schema = 2 }, func(m *Manifest) { delete(m.Artifacts, "pomec") }, func(m *Manifest) { m.Artifacts["pomec"] = "bad" }, func(m *Manifest) { m.Tools["other"] = strings.Repeat("a", 64) }, func(m *Manifest) { m.SourceFiles["../outside"] = strings.Repeat("a", 64) }, func(m *Manifest) { m.SourceFiles["/absolute"] = strings.Repeat("a", 64) }, func(m *Manifest) { m.SourceFiles["a\\b"] = strings.Repeat("a", 64) }} {
		m := validManifest()
		change(&m)
		data, _ := json.Marshal(m)
		if _, err := Decode(data); err == nil {
			t.Fatal("invalid manifest accepted", string(data))
		}
	}
	good, _ := json.Marshal(validManifest())
	if _, err := Decode(append(good, []byte(" {}")...)); err == nil {
		t.Fatal("trailing JSON accepted")
	}
	if _, err := Decode([]byte(strings.Replace(string(good), `"schemaVersion":1`, `"privatePath":"unused","schemaVersion":1`, 1))); err == nil {
		t.Fatal("unknown metadata accepted")
	}
	if _, err := Decode([]byte(strings.Repeat(" ", MaxManifestBytes+1))); err == nil {
		t.Fatal("oversized manifest accepted")
	}
}
func TestManifestRejectsChangedArtifacts(t *testing.T) {
	dir := t.TempDir()
	m := validManifest()
	for name := range m.Artifacts {
		path := filepath.Join(dir, name)
		if err := os.WriteFile(path, []byte(name), 0700); err != nil {
			t.Fatal(err)
		}
		m.Artifacts[name], _ = Digest(path)
	}
	if err := m.VerifyArtifacts(dir); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "pomec"), []byte("changed"), 0700); err != nil {
		t.Fatal(err)
	}
	if err := m.VerifyArtifacts(dir); err == nil {
		t.Fatal("changed driver accepted")
	}
}
func TestSourceInventoryDetectsAdditionsAndRejectsLinks(t *testing.T) {
	root := t.TempDir()
	for _, name := range []string{"go.mod", "frontend/cpp/main.cpp", "internal/one.go", "kir/ir.go", "tools/driver/main.go"} {
		path := filepath.Join(root, name)
		os.MkdirAll(filepath.Dir(path), 0755)
		os.WriteFile(path, []byte("input"), 0600)
	}
	before, err := SourceDigests(root)
	if err != nil {
		t.Fatal(err)
	}
	os.WriteFile(filepath.Join(root, "internal/new.go"), []byte("new input"), 0600)
	after, err := SourceDigests(root)
	if err != nil {
		t.Fatal(err)
	}
	if SameDigests(before, after) {
		t.Fatal("new implementation file was ignored")
	}
	if err := os.Symlink(filepath.Join(root, "internal/one.go"), filepath.Join(root, "internal/link.go")); err != nil {
		t.Fatal(err)
	}
	if _, err = SourceDigests(root); err == nil {
		t.Fatal("source symlink accepted")
	}
}
