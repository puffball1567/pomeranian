package kir

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"
)

func TestKIRNativeCompilerGate(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("POSIX shell compiler-sentinel probes")
	}
	if mode := os.Getenv("KIR_CPP_GATE_PROBE"); mode != "" {
		code := []byte("int main(){return 0;}\n")
		switch mode {
		case "foreign":
			foreignCompile(t, "c++", code)
		case "executable":
			runExecutableSource(t, BackendCPP, code)
		case "matrix":
			runForeignNativeMatrix(t, code, "", nil)
		default:
			t.Fatal("unknown gate probe", mode)
		}
		t.Fatal("gate probe reached native compilation")
	}
	self, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	for _, mode := range []string{"foreign", "executable", "matrix"} {
		for _, rejected := range []bool{false, true} {
			t.Run(mode+map[bool]string{false: "/missing", true: "/rejected"}[rejected], func(t *testing.T) {
				dir := t.TempDir()
				sentinel := filepath.Join(dir, "compiler-ran")
				for _, name := range []string{"c++", "g++", "clang++"} {
					if err := os.WriteFile(filepath.Join(dir, name), []byte("#!/bin/sh\n: > \"$KIR_GATE_SENTINEL\"\nexit 17\n"), 0700); err != nil {
						t.Fatal(err)
					}
				}
				checker, message := "", "KIR_KOICHIRO is required before generated C++ compilation"
				if rejected {
					checker, message = filepath.Join(dir, "checker"), "generated C++ Koichiro gate"
					if err := os.WriteFile(checker, []byte("#!/bin/sh\nprintf '%s\\n' '{\"version\":1,\"tool\":\"koichiro\",\"findings\":[{}]}'\nexit 1\n"), 0700); err != nil {
						t.Fatal(err)
					}
				}
				ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
				defer cancel()
				cmd := exec.CommandContext(ctx, self, "-test.run=^TestKIRNativeCompilerGate$", "-test.v")
				cmd.Env = append(os.Environ(), "KIR_CPP_GATE_PROBE="+mode, "KIR_KOICHIRO="+checker, "KIR_GATE_SENTINEL="+sentinel, "PATH="+dir+string(os.PathListSeparator)+os.Getenv("PATH"))
				out, err := cmd.CombinedOutput()
				if err == nil || !strings.Contains(string(out), message) {
					t.Fatalf("native helper did not reject missing/failed gate: %v %s", err, out)
				}
				if _, err := os.Stat(sentinel); !os.IsNotExist(err) {
					t.Fatal("compiler was started before successful checking", err)
				}
			})
		}
	}
}

func TestKIRNativeGateCompanionFlags(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("POSIX shell argument-recorder probe")
	}
	dir := t.TempDir()
	checker, log := filepath.Join(dir, "checker"), filepath.Join(dir, "arguments")
	script := "#!/bin/sh\nprintf '%s\\n' \"$@\" > \"$KIR_GATE_ARGUMENTS\"\nprintf '%s\\n' '{\"version\":1,\"tool\":\"koichiro\",\"findings\":[],\"coverage\":{\"unsafeVouches\":[]}}'\n"
	if err := os.WriteFile(checker, []byte(script), 0700); err != nil {
		t.Fatal(err)
	}
	t.Setenv("KIR_KOICHIRO", checker)
	t.Setenv("KIR_GATE_ARGUMENTS", log)
	checkForeignCPPTestSources(t, "primary.cpp", []string{"-Iheaders", "companion.cpp", "-DEXACT=1", "-fno-rtti"})
	data, err := os.ReadFile(log)
	if err != nil {
		t.Fatal(err)
	}
	if got, want := string(data), "--format=json\nprimary.cpp\ncompanion.cpp\n--\n-std=c++20\n-Iheaders\n-DEXACT=1\n-fno-rtti\n"; got != want {
		t.Fatalf("checker lost companion/compilation flags: %q, want %q", got, want)
	}
}
