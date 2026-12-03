package ownership

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func TestNimWeakIDArena(t *testing.T) {
	if _, err := exec.LookPath("nim"); err != nil {
		t.Skip("Nim 2.2 is not installed")
	}
	goBaseline := exec.Command("go", "test", "./testdata/tree")
	goBaseline.Env = append(os.Environ(), "GOCACHE="+filepath.Join(t.TempDir(), "go-cache"))
	if output, err := goBaseline.CombinedOutput(); err != nil {
		t.Fatalf("P1 Go baseline failed: %v\n%s", err, output)
	}
	binary := buildRuntime(t)
	output, err := exec.Command(binary).CombinedOutput()
	if err != nil {
		t.Fatalf("Nim P1 runtime failed: %v\n%s", err, output)
	}
	oracle, err := os.ReadFile(filepath.Join("testdata", "tree", "oracle.txt"))
	if err != nil {
		t.Fatal(err)
	}
	if strings.TrimSpace(string(output)) != strings.TrimSpace(string(oracle)) {
		t.Fatalf("runtime output = %q, oracle = %q", output, oracle)
	}
}

func TestNimWeakIDArenaAddressSanitizer(t *testing.T) {
	if _, err := os.Stat("/usr/lib/gcc/x86_64-linux-gnu/11/libasan.so"); err != nil {
		t.Skip("AddressSanitizer is not available")
	}
	binary := buildRuntime(t, "--passC:-fsanitize=address", "--passL:-fsanitize=address")
	command := exec.Command(binary)
	command.Env = append(os.Environ(), "ASAN_OPTIONS=detect_leaks=0:halt_on_error=1")
	if output, err := command.CombinedOutput(); err != nil {
		t.Fatalf("sanitized Nim P1 runtime failed: %v\n%s", err, output)
	}
}

func TestNimWeakIDArenaLeakSanitizer(t *testing.T) {
	if os.Getenv("GO_TO_NIM_SKIP_LSAN") == "1" {
		t.Skip("LSan is separated from the instrumentation run")
	}
	if _, err := exec.LookPath("clang"); err != nil {
		t.Skip("Clang LeakSanitizer is not available")
	}
	binary := buildRuntime(t, "--cc:clang", "--passC:-fsanitize=leak", "--passL:-fsanitize=leak")
	logPrefix := binary + ".lsan-report"
	if detail, err := runRuntimeLeakSanitizer(binary, logPrefix); err != nil {
		if strings.Contains(string(detail), "LeakSanitizer does not work under ptrace") {
			t.Skip("LeakSanitizer does not work under ptrace")
		}
		t.Fatalf("LSan rejected Nim P1 runtime: %v\n%s", err, detail)
	}
}

func runRuntimeLeakSanitizer(binary, logPrefix string) ([]byte, error) {
	var lastOutput []byte
	var lastErr error
	for attempt := 0; attempt < 3; attempt++ {
		command := exec.Command(binary)
		options := "LSAN_OPTIONS=exitcode=23:verbosity=2:log_threads=1"
		if attempt == 0 {
			options += ":log_path=" + logPrefix
		}
		command.Env = append(os.Environ(), options)
		output, err := command.CombinedOutput()
		detail := append([]byte(nil), output...)
		paths, _ := filepath.Glob(logPrefix + ".*")
		for _, path := range paths {
			if report, readErr := os.ReadFile(path); readErr == nil {
				detail = append(detail, report...)
			}
		}
		if err == nil || len(detail) != 0 {
			return detail, err
		}
		lastOutput, lastErr = detail, err
	}
	return lastOutput, lastErr
}

func TestNimWeakIDArenaUndefinedBehaviorSanitizer(t *testing.T) {
	if _, err := exec.LookPath("clang"); err != nil {
		t.Skip("Clang UndefinedBehaviorSanitizer is not available")
	}
	binary := buildRuntime(t,
		"--cc:clang",
		"--passC:-fsanitize=undefined",
		"--passC:-fno-sanitize-recover=all",
		"--passC:-fno-omit-frame-pointer",
		"--passL:-fsanitize=undefined",
	)
	command := exec.Command(binary)
	command.Env = append(os.Environ(), "UBSAN_OPTIONS=halt_on_error=1:print_stacktrace=1")
	if output, err := command.CombinedOutput(); err != nil {
		t.Fatalf("UBSan rejected Nim P1 runtime: %v\n%s", err, output)
	}
}

func TestNimWeakIDArenaValgrind(t *testing.T) {
	if _, err := exec.LookPath("valgrind"); err != nil {
		t.Skip("Valgrind is not installed")
	}
	binary := buildRuntime(t)
	command := exec.Command("valgrind", "--quiet", "--error-exitcode=99", "--leak-check=full", "--show-leak-kinds=definite", binary)
	if output, err := command.CombinedOutput(); err != nil {
		t.Fatalf("Valgrind rejected Nim P1 runtime: %v\n%s", err, output)
	}
}

func TestNimBoundedContainers(t *testing.T) {
	fixture := filepath.Join("testdata", "runtime", "bounded_containers.nim")
	limits := []string{"-d:goTargetBoundedContainers", "-d:goTargetMaxSliceBytes=4", "-d:goTargetMaxMapEntries=2",
		"-d:goTargetMaxObjects=2", "-d:goTargetAllowAllocationAfterInit=false"}
	baseline := buildRuntimeFixture(t, fixture, limits...)
	if output, err := exec.Command(baseline).CombinedOutput(); err != nil || strings.TrimSpace(string(output)) != "1" {
		t.Fatalf("bounded container runtime = %v, output %q", err, output)
	}

	t.Run("Valgrind", func(t *testing.T) {
		if _, err := exec.LookPath("valgrind"); err != nil {
			t.Skip("Valgrind is not installed")
		}
		command := exec.Command("valgrind", "--quiet", "--error-exitcode=99", "--leak-check=full", "--show-leak-kinds=definite", baseline)
		if output, err := command.CombinedOutput(); err != nil {
			t.Fatalf("Valgrind rejected bounded containers: %v\n%s", err, output)
		}
	})

	t.Run("ASan", func(t *testing.T) {
		if _, err := exec.LookPath("gcc"); err != nil {
			t.Skip("GCC AddressSanitizer is not available")
		}
		binary := buildRuntimeFixture(t, fixture, append(limits,
			"--passC:-fsanitize=address", "--passL:-fsanitize=address")...)
		command := exec.Command(binary)
		command.Env = append(os.Environ(), "ASAN_OPTIONS=detect_leaks=0:halt_on_error=1")
		if output, err := command.CombinedOutput(); err != nil {
			t.Fatalf("ASan rejected bounded containers: %v\n%s", err, output)
		}
	})

	t.Run("LSan", func(t *testing.T) {
		if os.Getenv("GO_TO_NIM_SKIP_LSAN") == "1" {
			t.Skip("LSan is separated from the instrumentation run")
		}
		if _, err := exec.LookPath("clang"); err != nil {
			t.Skip("Clang LeakSanitizer is not available")
		}
		binary := buildRuntimeFixture(t, fixture, append(limits,
			"--cc:clang", "--passC:-fsanitize=leak", "--passL:-fsanitize=leak")...)
		detail, err := runRuntimeLeakSanitizer(binary, binary+".lsan-report")
		if err == nil {
			return
		}
		if strings.Contains(string(detail), "LeakSanitizer does not work under ptrace") {
			t.Skip("LeakSanitizer does not work under ptrace")
		}
		t.Fatalf("LSan rejected bounded containers: %v\n%s", err, detail)
	})

	t.Run("UBSan", func(t *testing.T) {
		if _, err := exec.LookPath("clang"); err != nil {
			t.Skip("Clang UndefinedBehaviorSanitizer is not available")
		}
		binary := buildRuntimeFixture(t, fixture, append(limits,
			"--cc:clang", "--passC:-fsanitize=undefined", "--passC:-fno-sanitize-recover=all",
			"--passC:-fno-omit-frame-pointer", "--passL:-fsanitize=undefined")...)
		command := exec.Command(binary)
		command.Env = append(os.Environ(), "UBSAN_OPTIONS=halt_on_error=1:print_stacktrace=1")
		if output, err := command.CombinedOutput(); err != nil {
			t.Fatalf("UBSan rejected bounded containers: %v\n%s", err, output)
		}
	})
}

func TestNimFixedArena(t *testing.T) {
	fixture := filepath.Join("testdata", "runtime", "fixed_arena.nim")
	limits := []string{
		"-d:useMalloc", "-d:goTargetBoundedContainers", "-d:goTargetFixedArena",
		"-d:goTargetMaxSliceBytes=8", "-d:goTargetMaxMapEntries=2", "-d:goTargetMaxObjects=16",
		"-d:goTargetAllowAllocationAfterInit=true",
		"--passC:-DGO_TARGET_ARENA_BYTES=65536", "--passC:-DGO_TARGET_MAX_OBJECTS=16",
		"--passC:-DGO_TARGET_ALLOW_ALLOCATION_AFTER_INIT=1",
		"--passL:-Wl,--wrap=malloc", "--passL:-Wl,--wrap=calloc",
		"--passL:-Wl,--wrap=realloc", "--passL:-Wl,--wrap=free",
	}
	baseline := buildFixedArenaRuntimeFixture(t, fixture, limits...)
	if output, err := exec.Command(baseline).CombinedOutput(); err != nil {
		t.Fatalf("fixed arena runtime = %v\n%s", err, output)
	}

	t.Run("Valgrind", func(t *testing.T) {
		if _, err := exec.LookPath("valgrind"); err != nil {
			t.Skip("Valgrind is not installed")
		}
		command := exec.Command("valgrind", "--quiet", "--error-exitcode=99", "--leak-check=full", "--show-leak-kinds=definite", baseline)
		if output, err := command.CombinedOutput(); err != nil {
			t.Fatalf("Valgrind rejected fixed arena: %v\n%s", err, output)
		}
	})

	t.Run("ASan", func(t *testing.T) {
		if _, err := exec.LookPath("gcc"); err != nil {
			t.Skip("GCC AddressSanitizer is not available")
		}
		binary := buildFixedArenaRuntimeFixture(t, fixture, append(limits,
			"--passC:-fsanitize=address", "--passL:-fsanitize=address")...)
		command := exec.Command(binary)
		command.Env = append(os.Environ(), "ASAN_OPTIONS=detect_leaks=0:halt_on_error=1")
		if output, err := command.CombinedOutput(); err != nil {
			t.Fatalf("ASan rejected fixed arena: %v\n%s", err, output)
		}
	})

	t.Run("LSan", func(t *testing.T) {
		if os.Getenv("GO_TO_NIM_SKIP_LSAN") == "1" {
			t.Skip("LSan is separated from the instrumentation run")
		}
		if _, err := exec.LookPath("clang"); err != nil {
			t.Skip("Clang LeakSanitizer is not available")
		}
		binary := buildFixedArenaRuntimeFixture(t, fixture, append(limits,
			"--cc:clang", "--passC:-fsanitize=leak", "--passL:-fsanitize=leak")...)
		detail, err := runRuntimeLeakSanitizer(binary, binary+".lsan-report")
		if err == nil {
			return
		}
		if strings.Contains(string(detail), "LeakSanitizer does not work under ptrace") {
			t.Skip("LeakSanitizer does not work under ptrace")
		}
		t.Fatalf("LSan rejected fixed arena: %v\n%s", err, detail)
	})

	t.Run("UBSan", func(t *testing.T) {
		if _, err := exec.LookPath("clang"); err != nil {
			t.Skip("Clang UndefinedBehaviorSanitizer is not available")
		}
		binary := buildFixedArenaRuntimeFixture(t, fixture, append(limits,
			"--cc:clang", "--passC:-fsanitize=undefined", "--passC:-fno-sanitize-recover=all",
			"--passC:-fno-omit-frame-pointer", "--passL:-fsanitize=undefined")...)
		command := exec.Command(binary)
		command.Env = append(os.Environ(), "UBSAN_OPTIONS=halt_on_error=1:print_stacktrace=1")
		if output, err := command.CombinedOutput(); err != nil {
			t.Fatalf("UBSan rejected fixed arena: %v\n%s", err, output)
		}
	})
}

func TestNimFixedArenaExhaustionIsDeterministic(t *testing.T) {
	fixture := filepath.Join("testdata", "runtime", "fixed_arena_exhaustion.nim")
	linkOptions := []string{
		"-d:useMalloc", "-d:goTargetBoundedContainers", "-d:goTargetFixedArena",
		"-d:goTargetMaxMapEntries=1", "-d:goTargetAllowAllocationAfterInit=true",
		"--passC:-DGO_TARGET_ALLOW_ALLOCATION_AFTER_INIT=1",
		"--passL:-Wl,--wrap=malloc", "--passL:-Wl,--wrap=calloc",
		"--passL:-Wl,--wrap=realloc", "--passL:-Wl,--wrap=free",
	}
	tests := []struct {
		name    string
		options []string
		reason  string
	}{
		{
			name: "maxObjects",
			options: []string{
				"-d:goTargetMaxSliceBytes=8", "-d:goTargetMaxObjects=2",
				"--passC:-DGO_TARGET_ARENA_BYTES=65536", "--passC:-DGO_TARGET_MAX_OBJECTS=2",
			},
			reason: "go-to-nim fixed arena: maxObjects exhausted",
		},
		{
			name: "arenaBytes",
			options: []string{
				"-d:goTargetMaxSliceBytes=160", "-d:goTargetMaxObjects=16",
				"--passC:-DGO_TARGET_ARENA_BYTES=256", "--passC:-DGO_TARGET_MAX_OBJECTS=16",
			},
			reason: "go-to-nim fixed arena: arenaBytes exhausted",
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			options := append(append([]string(nil), linkOptions...), test.options...)
			binary := buildFixedArenaRuntimeFixture(t, fixture, options...)
			output, err := exec.Command(binary).CombinedOutput()
			if err == nil || !strings.Contains(string(output), test.reason) {
				t.Fatalf("fixed arena exhaustion = %v, output %q, want %q", err, output, test.reason)
			}
		})
	}
}

func TestNimFixedArenaRejectsAllocationAfterFreeze(t *testing.T) {
	fixture := filepath.Join("testdata", "runtime", "fixed_arena_freeze.nim")
	options := []string{
		"-d:useMalloc", "-d:goTargetBoundedContainers", "-d:goTargetFixedArena",
		"-d:goTargetMaxSliceBytes=8", "-d:goTargetMaxMapEntries=1", "-d:goTargetMaxObjects=8",
		"-d:goTargetAllowAllocationAfterInit=false",
		"--passC:-DGO_TARGET_ARENA_BYTES=65536", "--passC:-DGO_TARGET_MAX_OBJECTS=8",
		"--passC:-DGO_TARGET_ALLOW_ALLOCATION_AFTER_INIT=0",
		"--passL:-Wl,--wrap=malloc", "--passL:-Wl,--wrap=calloc",
		"--passL:-Wl,--wrap=realloc", "--passL:-Wl,--wrap=free",
	}
	binary := buildFixedArenaRuntimeFixture(t, fixture, options...)
	output, err := exec.Command(binary).CombinedOutput()
	const reason = "go-to-nim fixed arena: allocation attempted after initialization freeze"
	if err == nil || !strings.Contains(string(output), reason) {
		t.Fatalf("fixed arena freeze = %v, output %q, want %q", err, output, reason)
	}
}

func buildRuntime(t *testing.T, extraOptions ...string) string {
	return buildRuntimeFixture(t, filepath.Join("testdata", "runtime", "workload.nim"), extraOptions...)
}

func buildRuntimeFixture(t *testing.T, fixture string, extraOptions ...string) string {
	t.Helper()
	if _, err := exec.LookPath("nim"); err != nil {
		t.Skip("Nim 2.2 is not installed")
	}
	temp := t.TempDir()
	binary := filepath.Join(temp, "weak_runtime")
	options := []string{"c", "--mm:arc", "--hints:off", "--warnings:off",
		"--path:" + filepath.Clean("."),
		"--nimcache:" + filepath.Join(temp, "nimcache"),
		"--out:" + binary,
	}
	options = append(options, extraOptions...)
	options = append(options, fixture)
	build := exec.Command("nim", options...)
	if output, err := build.CombinedOutput(); err != nil {
		t.Fatalf("Nim P1 runtime failed to compile: %v\n%s", err, output)
	}
	return binary
}

func buildFixedArenaRuntimeFixture(t *testing.T, fixture string, extraOptions ...string) string {
	t.Helper()
	if _, err := exec.LookPath("nim"); err != nil {
		t.Skip("Nim 2.2 is not installed")
	}
	temp := t.TempDir()
	fixtureSource, err := os.ReadFile(fixture)
	if err != nil {
		t.Fatal(err)
	}
	nimPath := filepath.Join(temp, "fixed_arena.nim")
	combined := append([]byte(NimRuntime()), fixtureSource...)
	if err := os.WriteFile(nimPath, combined, 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(temp, "go_target_arena.c"), []byte(FixedArenaSource()), 0o600); err != nil {
		t.Fatal(err)
	}
	binary := filepath.Join(temp, "fixed_arena")
	options := []string{"c", "--mm:arc", "--hints:off", "--warnings:off",
		"--nimcache:" + filepath.Join(temp, "nimcache"),
		"--out:" + binary,
	}
	options = append(options, extraOptions...)
	options = append(options, nimPath)
	build := exec.Command("nim", options...)
	if output, err := build.CombinedOutput(); err != nil {
		t.Fatalf("fixed arena runtime failed to compile: %v\n%s", err, output)
	}
	return binary
}
