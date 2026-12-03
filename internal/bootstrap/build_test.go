package bootstrap

import (
	"bytes"
	"context"
	"encoding/json"
	"go-to-nim/internal/bundle"
	"go-to-nim/internal/kenbigate"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// Child invocations emulate tools without compiling or running any native code.
func TestMain(m *testing.M) {
	if os.Getenv("POMERANIAN_BOOTSTRAP_HELPER") == "1" {
		os.Exit(helper())
	}
	os.Exit(m.Run())
}
func helper() int {
	args := os.Args[1:]
	mode := os.Getenv("POMERANIAN_BOOTSTRAP_CASE")
	record := func(s string) {
		f, err := os.OpenFile(os.Getenv("POMERANIAN_BOOTSTRAP_LOG"), os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0600)
		if err != nil {
			panic(err)
		}
		defer f.Close()
		f.WriteString(s + "\n")
	}
	if len(args) > 0 && args[0] == "--format=json" {
		report := kenbigate.Report{Version: 1, Tool: "kenbi", Findings: []kenbigate.Finding{}, Scope: []kenbigate.FileScope{}, Coverage: kenbigate.Coverage{Red: new(int), UnsafeVouches: []any{}}}
		control := len(args) > 1 && strings.HasSuffix(args[1], "kenbi-positive.cpp")
		for _, name := range args[1:] {
			if name == "--" {
				break
			}
			s := kenbigate.FileScope{File: name, Functions: 1, Axes: map[string]kenbigate.Axis{}}
			for _, axis := range []string{"ownership", "bounds", "initialisation"} {
				s.Axes[axis] = kenbigate.Axis{Mode: "file", Checked: 1, Unchecked: []string{}}
			}
			report.Scope = append(report.Scope, s)
		}
		status := 0
		if control {
			record("control")
			status = 1
			for _, code := range []string{"DOUBLE_FREE", "UNVALIDATED_INDEX", "USE_OF_UNINITIALIZED", "UNUSED_MUST_USE"} {
				report.Findings = append(report.Findings, kenbigate.Finding{Code: code, Severity: "error"})
			}
			for _, symbol := range []string{"gateMinimum", "gateOrder", "gateStrictOrder", "gateMaintained", "gateRelationStart", "gateFreshMinimum", "gateNarrowMinimum", "gateWideUnsigned", "gateEqualLeft", "gateEqualRight", "gateDefaultMinimum"} {
				report.Findings = append(report.Findings, kenbigate.Finding{Code: "INVARIANT_NOT_MAINTAINED", Severity: "error", Message: "'" + symbol + "'"})
			}
			if mode == "missing-control" {
				report.Findings = report.Findings[:2]
			}
		} else {
			record("check")
			switch mode {
			case "missing-scope":
				report.Scope = nil
			case "disabled-axis":
				report.Scope[0].Axes["bounds"] = kenbigate.Axis{Mode: "off"}
			case "duplicate-scope":
				report.Scope = append(report.Scope, report.Scope[0])
			case "vouch":
				report.Coverage.UnsafeVouches = []any{"override"}
			case "finding":
				report.Findings = []kenbigate.Finding{{Code: "LEAK", Severity: "error"}}
			case "malformed":
				os.Stdout.WriteString("{}")
				return 0
			}
		}
		json.NewEncoder(os.Stdout).Encode(report)
		return status
	}
	if len(args) > 0 && args[0] == "build" {
		record("go")
	} else {
		record("cxx")
		if mode == "compile-fails" {
			return 2
		}
		if mode == "changed-source" {
			os.WriteFile(filepath.Join(os.Getenv("POMERANIAN_BOOTSTRAP_ROOT"), "frontend/cpp/main.cpp"), []byte("changed"), 0600)
		}
	}
	for i, arg := range args {
		if arg == "-o" && i+1 < len(args) {
			if err := os.WriteFile(args[i+1], []byte("fake tool artifact"), 0700); err != nil {
				panic(err)
			}
			return 0
		}
	}
	return 3
}
func fixture(t *testing.T) (Options, string) {
	t.Helper()
	root := filepath.Join(t.TempDir(), "source with spaces")
	for _, name := range []string{"go.mod", "frontend/cpp/main.cpp", "internal/driver.go", "kir/ir.go", "tools/pomec/main.go", "tools/pomeranian-bindings/main.go"} {
		p := filepath.Join(root, name)
		if err := os.MkdirAll(filepath.Dir(p), 0755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte("fixture"), 0600); err != nil {
			t.Fatal(err)
		}
	}
	executable, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	log := filepath.Join(t.TempDir(), "calls")
	t.Setenv("POMERANIAN_BOOTSTRAP_HELPER", "1")
	t.Setenv("POMERANIAN_BOOTSTRAP_LOG", log)
	t.Setenv("POMERANIAN_BOOTSTRAP_ROOT", root)
	return Options{Root: root, Output: filepath.Join(t.TempDir(), "bundle"), Kenbi: executable, CXX: executable, Go: executable}, log
}
func TestBuildOrdersChecksAndStagesBundle(t *testing.T) {
	o, log := fixture(t)
	var out bytes.Buffer
	if err := Build(context.Background(), o, &out); err != nil {
		t.Fatal(err, out.String())
	}
	calls, err := os.ReadFile(log)
	if err != nil {
		t.Fatal(err)
	}
	if string(calls) != "control\ncheck\ncxx\ngo\ngo\n" {
		t.Fatal("build started before mandatory checks", string(calls))
	}
	data, err := os.ReadFile(filepath.Join(o.Output, "build-manifest.json"))
	if err != nil {
		t.Fatal(err)
	}
	var m bundle.Manifest
	if err = json.Unmarshal(data, &m); err != nil {
		t.Fatal(err)
	}
	if m.Product != "Pomeranian" || m.Schema != 1 || len(m.Artifacts) != 3 || len(m.Tools) != 3 || len(m.SourceFiles) != 6 {
		t.Fatal("incomplete bundle provenance", m)
	}
	if m.CompilerName() != "pomec" {
		t.Fatal("bootstrap did not emit canonical compiler", m.Artifacts)
	}
	if bytes.Contains(data, []byte(o.Root)) {
		t.Fatal("private root leaked into manifest")
	}
	for name, expected := range m.Artifacts {
		actual, err := bundle.Digest(filepath.Join(o.Output, name))
		if err != nil || actual != expected {
			t.Fatal("artifact digest mismatch", name, err)
		}
	}
	before := string(calls)
	if err = Build(context.Background(), o, &out); err == nil {
		t.Fatal("existing bundle overwritten")
	}
	calls, _ = os.ReadFile(log)
	if string(calls) != before {
		t.Fatal("tools invoked despite existing output")
	}
}
func TestBuildRejectsUncheckedSourcesBeforeCompiler(t *testing.T) {
	for _, mode := range []string{"missing-control", "missing-scope", "disabled-axis", "duplicate-scope", "vouch", "finding", "malformed"} {
		t.Run(mode, func(t *testing.T) {
			o, log := fixture(t)
			t.Setenv("POMERANIAN_BOOTSTRAP_CASE", mode)
			if err := Build(context.Background(), o, &bytes.Buffer{}); err == nil {
				t.Fatal("unchecked source accepted")
			}
			calls, _ := os.ReadFile(log)
			if bytes.Contains(calls, []byte("cxx")) || bytes.Contains(calls, []byte("go")) {
				t.Fatal("compiler invoked after failed gate", string(calls))
			}
			if _, err := os.Stat(o.Output); !os.IsNotExist(err) {
				t.Fatal("failed build published output")
			}
			stage, _ := filepath.Glob(filepath.Join(filepath.Dir(o.Output), ".pomeranian-build-*"))
			if len(stage) != 0 {
				t.Fatal("staging leaked")
			}
		})
	}
}
func TestBuildFailureAndSourceChangesLeaveNoBundle(t *testing.T) {
	for _, mode := range []string{"compile-fails", "changed-source"} {
		t.Run(mode, func(t *testing.T) {
			o, _ := fixture(t)
			t.Setenv("POMERANIAN_BOOTSTRAP_CASE", mode)
			if err := Build(context.Background(), o, &bytes.Buffer{}); err == nil {
				t.Fatal("failed or stale build accepted")
			}
			if _, err := os.Stat(o.Output); !os.IsNotExist(err) {
				t.Fatal("failed build published output")
			}
			stage, _ := filepath.Glob(filepath.Join(filepath.Dir(o.Output), ".pomeranian-build-*"))
			if len(stage) != 0 {
				t.Fatal("staging leaked")
			}
		})
	}
}
