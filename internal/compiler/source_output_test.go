package compiler

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

func sourceOutputProfile(tb testing.TB) TargetProfile {
	tb.Helper()
	path := filepath.Join(tb.TempDir(), "profile.json")
	if err := os.WriteFile(path, []byte(targetProfileV3JSON(freestandingRuntimeJSON)), 0600); err != nil {
		tb.Fatal(err)
	}
	loaded, err := loadTargetProfile(path)
	if err != nil {
		tb.Fatal(err)
	}
	return loaded.Profile
}

func TestSourceOutputPreservesCheckedArtifacts(t *testing.T) {
	profile := sourceOutputProfile(t)
	for _, fixture := range []string{
		"p0_freestanding_direct_c", "p0_freestanding_direct_c_bool", "p0_freestanding_direct_c_signed",
		"p0_freestanding_direct_c_locals", "p0_freestanding_direct_c_if", "p0_freestanding_cpp_return",
		"p0_freestanding_cpp_else_if", "p0_freestanding_cpp_if_init", "p0_freestanding_cpp_updates",
		"p0_freestanding_cpp_assignment",
		"p0_freestanding_cpp_declaration",
	} {
		t.Run(fixture, func(t *testing.T) {
			path := filepath.Join("testdata", fixture)
			nim, diagnostics := compileDir(path, &profile)
			if len(diagnostics) != 0 {
				t.Fatal(formatDiagnostics(diagnostics))
			}
			kir, diagnostics := compileDirWithOutput(path, &profile, sourceOutputKIR)
			if len(diagnostics) != 0 {
				t.Fatal(formatDiagnostics(diagnostics))
			}
			if len(nim.NimSource) == 0 || len(kir.NimSource) != 0 || len(kir.KIR) == 0 {
				t.Fatal("source route was not selected")
			}
			for _, pair := range []struct {
				name        string
				left, right []byte
			}{
				{"KIR", nim.KIR, kir.KIR}, {"freestanding IR", nim.FreestandingIR, kir.FreestandingIR},
				{"ABI manifest", nim.ABIManifest, kir.ABIManifest}, {"C header", nim.CHeader, kir.CHeader},
				{"Go facade", nim.GoFacade, kir.GoFacade},
			} {
				if !bytes.Equal(pair.left, pair.right) {
					t.Fatalf("%s changed between routes", pair.name)
				}
			}
			var a, b Report
			if err := json.Unmarshal(nim.ProfileJSON, &a); err != nil {
				t.Fatal(err)
			}
			if err := json.Unmarshal(kir.ProfileJSON, &b); err != nil {
				t.Fatal(err)
			}
			if a.NimTarget == "" || a.SourcePreparation != "" || b.NimTarget != "" || b.SourcePreparation != "checked-go-to-kir" {
				t.Fatal("profile does not identify source preparation")
			}
			a.NimTarget, b.SourcePreparation = "", ""
			if !reflect.DeepEqual(a, b) {
				t.Fatal("source audits, work bounds or ABI evidence changed")
			}
		})
	}
}

func TestSourceOutputRetainsSharedRejections(t *testing.T) {
	profile := sourceOutputProfile(t)
	for _, tc := range []struct{ fixture, reason string }{
		{"reject_import", "outside the current P0 module"}, {"reject_build_tag", "build tags"},
		{"reject_freestanding_runtime", "freestanding core"},
		{"target_recursion", "recursion"}, {"target_operation_limit", "maxOperationBudget"},
		{"target_function_literal", "operation bound"}, {"p1_handle", "freestanding core"},
	} {
		t.Run(tc.fixture, func(t *testing.T) {
			path := filepath.Join("testdata", tc.fixture)
			if info, err := os.Stat(path); err != nil || !info.IsDir() {
				t.Fatalf("missing rejection fixture: %v", err)
			}
			limits := profile
			if tc.fixture == "target_operation_limit" {
				limits.Execution.MaxOperationBudget = 10
				limits.Execution.MaxLoopIterations = 4
			}
			_, old := compileDir(path, &limits)
			result, current := compileDirWithOutput(path, &limits, sourceOutputKIR)
			if len(old) == 0 || !reflect.DeepEqual(old, current) {
				t.Fatalf("shared diagnostics changed:\nold %s\nnew %s", formatDiagnostics(old), formatDiagnostics(current))
			}
			if !strings.Contains(formatDiagnostics(current), tc.reason) {
				t.Fatalf("wrong rejection boundary: %s", formatDiagnostics(current))
			}
			if !reflect.DeepEqual(result, Result{}) {
				t.Fatal("rejected source returned artifacts")
			}
		})
	}
}

func TestSourceOutputRejectsInvalidRoutesAndRetainsNimAggregates(t *testing.T) {
	profile := sourceOutputProfile(t)
	for _, tc := range []struct {
		profile *TargetProfile
		output  sourceOutput
		reason  string
	}{
		{&profile, sourceOutput(255), "unknown source output"},
		{nil, sourceOutputKIR, "requires a freestanding target profile"},
		{&TargetProfile{}, sourceOutputKIR, "requires a freestanding target profile"},
	} {
		result, diagnostics := compileDirWithOutput("testdata/p0_freestanding_direct_c", tc.profile, tc.output)
		if !reflect.DeepEqual(result, Result{}) || !strings.Contains(formatDiagnostics(diagnostics), tc.reason) {
			t.Fatalf("route diagnostic: %s", formatDiagnostics(diagnostics))
		}
	}
	// Fixed-array/struct support remains on Nim, not accidentally accepted by KIR.
	result, diagnostics := compileDir("testdata/p0_freestanding_core", &profile)
	if len(diagnostics) != 0 || len(result.NimSource) == 0 {
		t.Fatalf("Nim aggregate path lost: %s", formatDiagnostics(diagnostics))
	}
	result, diagnostics = compileDirWithOutput("testdata/p0_freestanding_core", &profile, sourceOutputKIR)
	if !reflect.DeepEqual(result, Result{}) || !strings.Contains(formatDiagnostics(diagnostics), "KIR version 1 scalar profile") {
		t.Fatalf("KIR profile widened: %s", formatDiagnostics(diagnostics))
	}
}

func TestSourceOutputRetainsParseAndTypeErrors(t *testing.T) {
	profile := sourceOutputProfile(t)
	for _, source := range []string{"package p\nfunc Result(", "package p\nfunc Result() int32 { return true }"} {
		dir := t.TempDir()
		if err := os.WriteFile(filepath.Join(dir, "go.mod"), []byte("module invalidsource\n\ngo 1.23\n"), 0600); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(dir, "core.go"), []byte(source), 0600); err != nil {
			t.Fatal(err)
		}
		_, old := compileDir(dir, &profile)
		result, current := compileDirWithOutput(dir, &profile, sourceOutputKIR)
		if len(old) == 0 || !reflect.DeepEqual(old, current) || !reflect.DeepEqual(result, Result{}) {
			t.Fatalf("parse/type checking changed: old=%s new=%s", formatDiagnostics(old), formatDiagnostics(current))
		}
	}
}

func TestDirectCPPBuildDoesNotRequireNim(t *testing.T) {
	if _, err := exec.LookPath("c++"); err != nil {
		t.Skip("C++ compiler unavailable")
	}
	bin := t.TempDir()
	// If any Nim command is attempted, fail the build immediately.
	if err := os.WriteFile(filepath.Join(bin, "nim"), []byte("#!/bin/sh\nexit 97\n"), 0700); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", bin+string(os.PathListSeparator)+os.Getenv("PATH"))
	profile := writeTargetProfile(t, targetProfileV3JSON(freestandingRuntimeJSON))
	dir := t.TempDir()
	artifacts, diagnostics := BuildDirWithOptions(context.Background(), "testdata/p0_freestanding_cpp_updates", dir, BuildOptions{Backend: BackendDirectCPP, TargetProfilePath: profile})
	if len(diagnostics) != 0 {
		t.Fatal(formatDiagnostics(diagnostics))
	}
	if artifacts.NimSource != "" || artifacts.FreestandingCPPSource == "" {
		t.Fatal("wrong artifact route")
	}
	for _, name := range []string{"generated.nim", ".nimcache"} {
		if _, err := os.Stat(filepath.Join(dir, name)); !os.IsNotExist(err) {
			t.Fatalf("unexpected Nim artifact %s: %v", name, err)
		}
	}
	encoded, err := os.ReadFile(artifacts.ProfileReport)
	if err != nil {
		t.Fatal(err)
	}
	var report map[string]any
	if err := json.Unmarshal(encoded, &report); err != nil {
		t.Fatal(err)
	}
	if _, exists := report["nimTarget"]; exists {
		t.Fatal("Direct C++ still advertises a Nim target")
	}
	if report["sourcePreparation"] != "checked-go-to-kir" || report["nativeBackend"] != "direct-cpp" {
		t.Fatalf("source route absent: %s", encoded)
	}
}

// This measures fresh parsing/checking/lowering per iteration, with OS file
// caches warm. It excludes building the compiler, native compilation, and
// external Nim execution; do not report it as end-to-end cold build time.
func BenchmarkSourcePreparation(b *testing.B) {
	profile := sourceOutputProfile(b)
	for _, count := range []int{1, 32, 128} {
		b.Run(fmt.Sprintf("functions_%d", count), func(b *testing.B) {
			dir := b.TempDir()
			if err := os.WriteFile(filepath.Join(dir, "go.mod"), []byte("module preparationbench\n\ngo 1.23\n"), 0600); err != nil {
				b.Fatal(err)
			}
			var source strings.Builder
			source.WriteString("package bench\nfunc Result() int32 { return F0(3) }\n")
			for i := 0; i < count; i++ {
				fmt.Fprintf(&source, "func F%d(x int32) int32 { x += %d; if x < 0 { x = -x }; return x }\n", i, i+1)
			}
			if err := os.WriteFile(filepath.Join(dir, "core.go"), []byte(source.String()), 0600); err != nil {
				b.Fatal(err)
			}
			for _, mode := range []struct {
				name   string
				output sourceOutput
			}{{"nim-source", sourceOutputNim}, {"kir-only", sourceOutputKIR}} {
				b.Run(mode.name, func(b *testing.B) {
					b.ReportAllocs()
					b.ResetTimer()
					var result Result
					for i := 0; i < b.N; i++ {
						var diagnostics []Diagnostic
						result, diagnostics = compileDirWithOutput(dir, &profile, mode.output)
						if len(diagnostics) != 0 {
							b.Fatal(formatDiagnostics(diagnostics))
						}
					}
					b.StopTimer()
					b.ReportMetric(float64(len(result.NimSource)), "nim-bytes/op")
					b.ReportMetric(float64(len(result.KIR)), "kir-bytes/op")
				})
			}
		})
	}
}
