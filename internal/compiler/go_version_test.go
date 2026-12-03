package compiler

import (
	"encoding/json"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

func TestFindModuleReadsSupportedUpstreamGoVersions(t *testing.T) {
	for _, version := range []string{"1.23", "1.26", "1.27"} {
		t.Run(version, func(t *testing.T) {
			root := t.TempDir()
			if err := os.WriteFile(filepath.Join(root, "go.mod"), []byte("module version.test\n\ngo "+version+"\n"), 0o600); err != nil {
				t.Fatal(err)
			}
			moduleRoot, modulePath, gotVersion, err := findModule(root)
			if err != nil {
				t.Fatal(err)
			}
			if moduleRoot != root || modulePath != "version.test" || gotVersion != version {
				t.Fatalf("findModule = %q, %q, %q", moduleRoot, modulePath, gotVersion)
			}
		})
	}
}

func TestGoVersionRangeMatchesSupportedUpstream(t *testing.T) {
	for _, version := range []string{"1.23", "1.24", "1.25", "1.26", "1.27", "1.27.1"} {
		if err := validateGoVersion(version); err != nil {
			t.Errorf("validateGoVersion(%q): %v", version, err)
		}
	}
	for _, version := range []string{"", "1", "1.22", "1.28", "2.0", "go1.27", "1.next"} {
		if err := validateGoVersion(version); err == nil {
			t.Errorf("validateGoVersion(%q) unexpectedly succeeded", version)
		}
	}
}

func TestCompileUsesActiveUpstreamGoFamily(t *testing.T) {
	version := strings.TrimPrefix(runtime.Version(), "go")
	parts := strings.Split(version, ".")
	if len(parts) < 2 || parts[0] != "1" {
		t.Skipf("non-release Go toolchain %q", runtime.Version())
	}
	family := parts[0] + "." + parts[1]
	if err := validateGoVersion(family); err != nil {
		t.Skipf("active Go toolchain %q is outside the aligned matrix", runtime.Version())
	}
	root := t.TempDir()
	files := map[string]string{
		"go.mod":   "module activeversion.test\n\ngo " + family + "\n",
		"input.go": "package activeversion\n\nfunc Result() int32 { return int32(1) }\n",
	}
	for name, contents := range files {
		if err := os.WriteFile(filepath.Join(root, name), []byte(contents), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	result, diagnostics := CompileDir(root)
	if len(diagnostics) != 0 {
		t.Fatalf("CompileDir diagnostics:\n%s", formatDiagnostics(diagnostics))
	}
	var report Report
	if err := json.Unmarshal(result.ProfileJSON, &report); err != nil {
		t.Fatal(err)
	}
	if report.GoSemantics != family || !strings.Contains(string(result.NimSource), "# Go semantics: "+family+";") {
		t.Fatalf("Go semantics report/source = %q/%q, want %q", report.GoSemantics, result.NimSource, family)
	}
}
