package nativebuild

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"
)

func phases(t *testing.T, path string) []string {
	t.Helper()
	data, _ := os.ReadFile(path)
	var result []string
	for _, line := range bytes.Split(bytes.TrimSpace(data), []byte("\n")) {
		if len(line) == 0 {
			continue
		}
		var call struct{ Phase string }
		if err := json.Unmarshal(line, &call); err != nil {
			t.Fatal(err)
		}
		result = append(result, call.Phase)
	}
	return result
}

func noStage(t *testing.T, output string) {
	t.Helper()
	paths, err := filepath.Glob(filepath.Join(filepath.Dir(output), ".pomec-build-*"))
	if err != nil || len(paths) != 0 {
		t.Fatal("native build staging leaked", paths, err)
	}
}

func TestBuildRejectsUnauditableFreestandingObjects(t *testing.T) {
	for _, test := range []struct{ mode, feature string }{
		{"freestanding-atomic", "atomic"},
		{"freestanding-native-struct", "native struct"},
		{"freestanding-aggregate-cast", "aggregate"},
	} {
		t.Run(test.feature, func(t *testing.T) {
			o, calls := fixture(t)
			o.Object = true
			o.Source.Freestanding = true
			o.Source.FreestandingMaxRecordFields = 1
			o.Source.FreestandingMaxArrayElements = 4
			t.Setenv("POMEC_NATIVE_CASE", test.mode)
			previous := append(artifact("object-file"), []byte("previous artifact")...)
			if err := os.WriteFile(o.Output, previous, 0600); err != nil {
				t.Fatal(err)
			}
			err := Build(context.Background(), o, &bytes.Buffer{})
			if err == nil || !strings.Contains(err.Error(), "freestanding "+test.feature+" object audit: read ELF symbols") {
				t.Fatalf("unauditable object was not rejected: %v", err)
			}
			if got, err := os.ReadFile(o.Output); err != nil || !bytes.Equal(got, previous) {
				t.Fatal("failed audit changed the previous object", err)
			}
			if got := phases(t, calls); !reflect.DeepEqual(got, []string{"frontend", "control", "check", "cxx"}) {
				t.Fatal("unexpected process order", got)
			}
			noStage(t, o.Output)
		})
	}
}

func TestBuildChecksBeforeCompileAndAtomicallyReplaces(t *testing.T) {
	o, calls := fixture(t)
	dir := filepath.Dir(o.Output)
	o.IncludeDirs, o.LibraryDirs = []string{dir}, []string{dir}
	o.Libraries = []string{"pthread"}
	os.WriteFile(o.Output, []byte("previous executable"), 0700)
	var log bytes.Buffer
	if err := Build(context.Background(), o, &log); err != nil {
		t.Fatal(err, log.String())
	}
	if !reflect.DeepEqual(phases(t, calls), []string{"frontend", "control", "check", "cxx"}) {
		t.Fatal("compilation did not follow verification", phases(t, calls))
	}
	data, _ := os.ReadFile(o.Output)
	if !bytes.Equal(data, artifact("")) {
		t.Fatal("completed build not published")
	}
	noStage(t, o.Output)
	raw, _ := os.ReadFile(calls)
	var checkerArgs, compilerArgs []string
	for _, line := range bytes.Split(bytes.TrimSpace(raw), []byte("\n")) {
		var call struct {
			Phase string
			Args  []string
		}
		json.Unmarshal(line, &call)
		if call.Phase == "check" {
			checkerArgs = call.Args
		}
		if call.Phase == "cxx" {
			compilerArgs = call.Args
		}
	}
	has := func(args []string, arg string) bool {
		for _, value := range args {
			if value == arg {
				return true
			}
		}
		return false
	}
	if !has(checkerArgs, "-O2") || !has(checkerArgs, "-I"+dir) || !has(compilerArgs, "-I"+dir) || !has(compilerArgs, "-L"+dir) || !has(compilerArgs, "-lpthread") || !has(compilerArgs, "-O2") {
		t.Fatal("native search/optimization flags changed", checkerArgs, compilerArgs)
	}
	for _, arg := range compilerArgs {
		if strings.Contains(arg, "koichiro-positive.cpp") {
			t.Fatal("invalid static control sent to compiler")
		}
	}
}

func TestFailuresPreservePreviousOutputAndCleanStage(t *testing.T) {
	for _, mode := range []string{"frontend-fails", "missing-control", "missing-must-use-control", "missing-invariant-control", "missing-relational-control", "missing-strict-relational-control", "missing-maintenance-control", "missing-relational-maintenance-control", "missing-snapshot-control", "missing-fixed-width-control", "missing-left-equality-control", "missing-right-equality-control", "missing-default-contract-control", "missing-scope", "disabled-axis", "finding", "red", "missing-red", "vouch", "malformed", "checker-mutates", "compile-fails", "missing-binary", "nonexecutable-binary", "compiler-mutates", "deadline", "wrong-format", "wrong-architecture", "object-file"} {
		t.Run(mode, func(t *testing.T) {
			o, calls := fixture(t)
			t.Setenv("POMEC_NATIVE_CASE", mode)
			os.WriteFile(o.Output, []byte("previous executable"), 0700)
			ctx := context.Background()
			if mode == "deadline" {
				var cancel context.CancelFunc
				ctx, cancel = context.WithTimeout(ctx, 200*time.Millisecond)
				defer cancel()
			}
			err := Build(ctx, o, &bytes.Buffer{})
			if err == nil {
				t.Fatal("failed build accepted")
			}
			if mode == "deadline" && !errors.Is(err, context.DeadlineExceeded) {
				t.Fatal("cancellation did not preserve context error", err)
			}
			data, _ := os.ReadFile(o.Output)
			if string(data) != "previous executable" {
				t.Fatal("failed build replaced output")
			}
			if mode == "frontend-fails" || strings.HasPrefix(mode, "missing-") && mode != "missing-binary" || mode == "disabled-axis" || mode == "finding" || mode == "red" || mode == "vouch" || mode == "malformed" || mode == "checker-mutates" {
				for _, phase := range phases(t, calls) {
					if phase == "cxx" {
						t.Fatal("compiler ran after an unsuccessful check")
					}
				}
			}
			noStage(t, o.Output)
		})
	}
}

func TestRefusesUnsafeOutputAndMissingCheckerBeforeChildren(t *testing.T) {
	for _, mode := range []string{"source", "source-extension", "frontend", "symlink", "directory", "nonexecutable", "missing-checker", "canceled", "protected-input"} {
		t.Run(mode, func(t *testing.T) {
			o, calls := fixture(t)
			ctx := context.Background()
			switch mode {
			case "source":
				o.Output = o.Source.SourceFile
			case "source-extension":
				o.Output = filepath.Join(filepath.Dir(o.Output), "module.pome")
			case "frontend":
				o.Output = o.Source.Frontend
			case "symlink":
				os.Symlink(o.Source.SourceFile, o.Output)
			case "directory":
				os.Mkdir(o.Output, 0700)
			case "nonexecutable":
				os.WriteFile(o.Output, []byte("keep"), 0600)
			case "protected-input":
				config := filepath.Join(filepath.Dir(o.Output), "settings")
				os.WriteFile(config, []byte("project settings"), 0700)
				os.Link(config, o.Output)
				o.ProtectedInputs = []string{config}
			case "missing-checker":
				o.Koichiro = ""
			case "canceled":
				var cancel context.CancelFunc
				ctx, cancel = context.WithCancel(ctx)
				cancel()
			}
			if err := Build(ctx, o, &bytes.Buffer{}); err == nil {
				t.Fatal("unsafe build accepted")
			}
			if len(phases(t, calls)) != 0 {
				t.Fatal("child ran before build preconditions")
			}
		})
	}
}
