package main

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestExecutableCLI(t *testing.T) {
	checkExecutableCLI(t, `const Card=(props:[2]int64):[2]int64=>[props[0]*2,props[1]+1];
const App=():int64=>{const measure=(row:[2]int64):int64=>row[0]+row[1];return measure(Card([20,1]));};`)
}

func TestRecordExecutableCLI(t *testing.T) {
	code, err := os.ReadFile("../../../../examples/components/record-props.km")
	if err != nil {
		t.Fatal(err)
	}
	checkExecutableCLI(t, string(code))
}

func TestValuePathExecutableCLI(t *testing.T) {
	code, err := os.ReadFile("../../../../examples/components/array-props.km")
	if err != nil {
		t.Fatal(err)
	}
	checkExecutableCLI(t, string(code))
}

func TestFunctionValueExecutableCLI(t *testing.T) {
	code, err := os.ReadFile("../../../../examples/components/callbacks.km")
	if err != nil {
		t.Fatal(err)
	}
	checkExecutableCLI(t, string(code))
}

func TestCallbackStorageExecutableCLI(t *testing.T) {
	code, err := os.ReadFile("../../../../examples/components/callback-props.km")
	if err != nil {
		t.Fatal(err)
	}
	checkExecutableCLI(t, string(code))
}

func TestFunctionNilExecutableCLI(t *testing.T) {
	code, err := os.ReadFile("../../../../examples/components/optional-callback.km")
	if err != nil {
		t.Fatal(err)
	}
	checkExecutableCLI(t, string(code))
}

func TestGenericExecutableCLI(t *testing.T) {
	code, err := os.ReadFile("../../../../examples/components/generic-props.km")
	if err != nil {
		t.Fatal(err)
	}
	checkExecutableCLI(t, string(code))
}

func checkExecutableCLI(t *testing.T, code string) {
	checkExecutableCLIFiles(t, map[string]string{"components.km": code}, "components.km")
}

func checkExecutableCLIFiles(t *testing.T, files map[string]string, entry string) {
	t.Helper()
	dir := t.TempDir()
	bridge := filepath.Join(dir, "bridge")
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()
	// Preserve the explicit local dependency bindings used to build this module.
	args := []string{"build", "-buildvcs=false"}
	if modfile := os.Getenv("KIR_BRIDGE_MODFILE"); modfile != "" {
		args = append(args, "-modfile="+modfile)
	}
	args = append(args, "-o", bridge, ".")
	if out, err := exec.CommandContext(ctx, "go", args...).CombinedOutput(); err != nil {
		t.Fatalf("CLI build: %v %s", err, out)
	}
	source := filepath.Join(dir, entry)
	for name, code := range files {
		path := filepath.Join(dir, name)
		if err := os.MkdirAll(filepath.Dir(path), 0700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(code), 0600); err != nil {
			t.Fatal(err)
		}
	}
	for _, backend := range []string{"go", "cpp"} {
		generated, err := exec.CommandContext(ctx, bridge, "-backend", backend, "-entry", "App", "-executable", source).CombinedOutput()
		if err != nil {
			t.Fatalf("emit %s: %v %s", backend, err, generated)
		}
		output := filepath.Join(dir, "program."+backend)
		binary := filepath.Join(dir, "program-"+backend)
		if err := os.WriteFile(output, generated, 0600); err != nil {
			t.Fatal(err)
		}
		compiler, args := "go", []string{"build", "-o", binary, output}
		if backend == "cpp" {
			compiler, args = "c++", []string{"-std=c++20", "-Wall", "-Wextra", "-Werror", "-O2", output, "-o", binary}
		}
		if out, err := exec.CommandContext(ctx, compiler, args...).CombinedOutput(); err != nil {
			t.Fatalf("compile: %v %s", err, out)
		}
		if out, err := exec.CommandContext(ctx, binary).CombinedOutput(); err != nil || string(out) != "42\n" {
			t.Fatalf("run: %v %s", err, out)
		}
	}
	out, err := exec.CommandContext(ctx, bridge, "-backend", "kir", "-entry", "App", "-executable", source).CombinedOutput()
	if err == nil || !strings.Contains(string(out), "requires go or cpp") {
		t.Fatalf("invalid target: %v %s", err, out)
	}
	t.Log("Checked const-arrow source -> production CLI -> executable Go/C++ -> 42; no handwritten entry driver")
}
