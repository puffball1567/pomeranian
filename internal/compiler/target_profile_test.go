package compiler

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

const validTargetProfileJSON = `{
  "version": 2,
  "target": "baremetal-test",
  "memory": {
    "allocator": "fixed-arena",
    "arenaBytes": 262144,
    "maxStaticBytes": 524288,
    "maxStackBytes": 65536,
    "maxObjects": 1024,
    "maxSliceBytes": 4096,
    "maxMapEntries": 128,
    "maxOwnershipDepth": 32,
    "allowAllocationAfterInit": false
  },
  "execution": {
    "maxLoopIterations": 10000,
    "maxOperationBudget": 120000
  }
}`

const hostedRuntimeJSON = `{
    "model": "hosted",
    "memoryManager": "arc",
    "operatingSystem": "required",
    "libc": "required",
    "startup": "nim",
    "exceptions": "enabled"
  }`

const freestandingRuntimeJSON = `{
    "model": "freestanding",
    "memoryManager": "none",
    "operatingSystem": "none",
    "libc": "none",
    "startup": "external",
    "exceptions": "disabled"
  }`

func TestTargetProfileCanonicalDigestIsDeterministic(t *testing.T) {
	firstPath := writeTargetProfile(t, validTargetProfileJSON)
	secondPath := writeTargetProfile(t, `{
		"execution":{"maxOperationBudget":120000,"maxLoopIterations":10000},
		"memory":{"maxMapEntries":128,"allowAllocationAfterInit":false,"maxOwnershipDepth":32,"maxSliceBytes":4096,"maxObjects":1024,"maxStackBytes":65536,"maxStaticBytes":524288,"arenaBytes":262144,"allocator":"fixed-arena"},
		"target":"baremetal-test","version":2}`)
	first, err := loadTargetProfile(firstPath)
	if err != nil {
		t.Fatal(err)
	}
	second, err := loadTargetProfile(secondPath)
	if err != nil {
		t.Fatal(err)
	}
	if first.Digest != second.Digest || !bytes.Equal(first.Canonical, second.Canonical) {
		t.Fatalf("canonical target profiles differ:\n%s %s\n%s %s", first.Canonical, first.Digest, second.Canonical, second.Digest)
	}
	if !strings.HasPrefix(first.Digest, "sha256:") || len(first.Digest) != len("sha256:")+64 {
		t.Fatalf("digest = %q, want a prefixed SHA-256 digest", first.Digest)
	}
}

func TestTargetProfileVersion3RuntimeContracts(t *testing.T) {
	for _, test := range []struct {
		name     string
		runtime  string
		expected TargetRuntimeContract
	}{
		{"hosted", hostedRuntimeJSON, hostedRuntimeContract()},
		{"freestanding", freestandingRuntimeJSON, TargetRuntimeContract{
			Model:           "freestanding",
			MemoryManager:   "none",
			OperatingSystem: "none",
			LibC:            "none",
			Startup:         "external",
			Exceptions:      "disabled",
		}},
	} {
		t.Run(test.name, func(t *testing.T) {
			path := writeTargetProfile(t, targetProfileV3JSON(test.runtime))
			loaded, err := loadTargetProfile(path)
			if err != nil {
				t.Fatal(err)
			}
			if loaded.Profile.Version != runtimeTargetProfileVersion || loaded.Profile.Runtime == nil ||
				loaded.Profile.effectiveRuntimeContract() != test.expected {
				t.Fatalf("runtime contract = %#v, want %#v", loaded.Profile.Runtime, test.expected)
			}
			if !bytes.Contains(loaded.Canonical, []byte(`"runtime":`)) {
				t.Fatalf("canonical profile omits declared runtime contract: %s", loaded.Canonical)
			}
		})
	}

	legacyPath := writeTargetProfile(t, validTargetProfileJSON)
	legacy, err := loadTargetProfile(legacyPath)
	if err != nil {
		t.Fatal(err)
	}
	if legacy.Profile.Runtime != nil || legacy.Profile.effectiveRuntimeContract() != hostedRuntimeContract() ||
		bytes.Contains(legacy.Canonical, []byte(`"runtime":`)) {
		t.Fatalf("version 2 compatibility changed: profile=%#v canonical=%s", legacy.Profile, legacy.Canonical)
	}
}

func TestTargetProfileRejectsInvalidContracts(t *testing.T) {
	tests := []struct {
		name   string
		input  string
		reason string
	}{
		{"duplicate key", strings.Replace(validTargetProfileJSON, `"version": 2`, `"version": 2, "version": 2`, 1), `duplicate JSON key "version"`},
		{"unknown field", strings.TrimSuffix(validTargetProfileJSON, "}") + `, "unexpected": true}`,
			`unknown field "unexpected"`},
		{"missing field", strings.Replace(validTargetProfileJSON, `    "maxObjects": 1024,`+"\n", "", 1), "missing required field memory.maxObjects"},
		{"missing static limit", strings.Replace(validTargetProfileJSON, `    "maxStaticBytes": 524288,`+"\n", "", 1), "missing required field memory.maxStaticBytes"},
		{"missing stack limit", strings.Replace(validTargetProfileJSON, `    "maxStackBytes": 65536,`+"\n", "", 1), "missing required field memory.maxStackBytes"},
		{"static below arena", strings.Replace(validTargetProfileJSON, `"maxStaticBytes": 524288`, `"maxStaticBytes": 262143`, 1), "memory.maxStaticBytes must not be smaller than memory.arenaBytes"},
		{"obsolete version", strings.Replace(validTargetProfileJSON, `"version": 2`, `"version": 1`, 1), "version must be 2 or 3"},
		{"version 2 runtime", targetProfileWithRuntimeJSON(validTargetProfileJSON, hostedRuntimeJSON), "runtime is available only in version 3"},
		{"version 3 missing runtime", strings.Replace(validTargetProfileJSON, `"version": 2`, `"version": 3`, 1), "missing required object runtime"},
		{"version 3 missing runtime field", strings.Replace(targetProfileV3JSON(hostedRuntimeJSON), `    "libc": "required",`+"\n", "", 1), "missing required field runtime.libc"},
		{"invalid hosted dependencies", strings.Replace(targetProfileV3JSON(hostedRuntimeJSON), `"memoryManager": "arc"`, `"memoryManager": "none"`, 1), "runtime.model hosted requires memoryManager=arc"},
		{"invalid freestanding dependencies", strings.Replace(targetProfileV3JSON(freestandingRuntimeJSON), `"libc": "none"`, `"libc": "required"`, 1), "runtime.model freestanding requires memoryManager=none"},
		{"zero limit", strings.Replace(validTargetProfileJSON, `"maxMapEntries": 128`, `"maxMapEntries": 0`, 1), "memory.maxMapEntries must be positive"},
		{"arena too small", strings.Replace(validTargetProfileJSON, `"arenaBytes": 262144`, `"arenaBytes": 255`, 1), "memory.arenaBytes must be at least 256"},
		{"nonportable limit", strings.Replace(validTargetProfileJSON, `"arenaBytes": 262144`, `"arenaBytes": 4294967296`, 1), "portable uint32 limit"},
		{"slice exceeds arena", strings.Replace(validTargetProfileJSON, `"maxSliceBytes": 4096`, `"maxSliceBytes": 300000`, 1), "memory.maxSliceBytes must not exceed memory.arenaBytes"},
		{"work exceeds budget", strings.Replace(validTargetProfileJSON, `"maxOperationBudget": 120000`, `"maxOperationBudget": 9999`, 1), "execution.maxLoopIterations must not exceed execution.maxOperationBudget"},
		{"missing bool", strings.Replace(validTargetProfileJSON, `    "maxOwnershipDepth": 32,`+"\n"+`    "allowAllocationAfterInit": false`, `    "maxOwnershipDepth": 32`, 1), "missing required field memory.allowAllocationAfterInit"},
		{"multiple values", validTargetProfileJSON + `{}`, "multiple JSON values are not allowed"},
		{"nonportable target", strings.Replace(validTargetProfileJSON, `"target": "baremetal-test"`, `"target": "組み込み"`, 1), "target must be a portable identifier"},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			path := writeTargetProfile(t, test.input)
			_, err := loadTargetProfile(path)
			if err == nil || !strings.Contains(err.Error(), filepath.Base(path)) || !strings.Contains(err.Error(), test.reason) {
				t.Fatalf("loadTargetProfile error = %v, want path and %q", err, test.reason)
			}
		})
	}
}

func TestBuildDirEmbedsStrictTargetProfile(t *testing.T) {
	if _, err := exec.LookPath("nim"); err != nil {
		t.Skip("Nim 2.2 is not installed")
	}
	profilePath := writeTargetProfile(t, targetProfileV3JSON(hostedRuntimeJSON))
	loaded, err := loadTargetProfile(profilePath)
	if err != nil {
		t.Fatal(err)
	}
	artifacts, diagnostics := BuildDirWithOptions(
		context.Background(),
		filepath.Join("testdata", "p0_core"),
		t.TempDir(),
		BuildOptions{Backend: BackendC, TargetProfilePath: profilePath},
	)
	if len(diagnostics) != 0 {
		t.Fatalf("BuildDirWithOptions diagnostics:\n%s", formatDiagnostics(diagnostics))
	}
	if artifacts.TargetProfileDigest != loaded.Digest {
		t.Fatalf("artifact digest = %q, want %q", artifacts.TargetProfileDigest, loaded.Digest)
	}
	reportBytes, err := os.ReadFile(artifacts.ProfileReport)
	if err != nil {
		t.Fatal(err)
	}
	var report struct {
		NimTarget              string        `json:"nimTarget"`
		TargetProfile          TargetProfile `json:"targetProfile"`
		TargetProfileDigest    string        `json:"targetProfileDigest"`
		TargetProfileCanonical string        `json:"targetProfileCanonical"`
		TargetRuntimeContract  struct {
			Contract  TargetRuntimeContract `json:"contract"`
			Declared  bool                  `json:"declared"`
			Buildable bool                  `json:"buildable"`
		} `json:"targetRuntimeContract"`
		TargetProfileEnforcement struct {
			Phase          string   `json:"phase"`
			BoundsEnforced bool     `json:"boundsEnforced"`
			Enforced       []string `json:"enforced"`
			Arena          struct {
				DynamicCapacityBytes     uint64 `json:"dynamicCapacityBytes"`
				MaxDynamicAllocations    uint64 `json:"maxDynamicAllocations"`
				RuntimeHighWaterCounters bool   `json:"runtimeHighWaterCounters"`
				StaticMetadataIncluded   bool   `json:"staticMetadataIncluded"`
			} `json:"arena"`
		} `json:"targetProfileEnforcement"`
		NativeMemoryEvidence struct {
			Format                   string `json:"format"`
			WritableLoadBytes        uint64 `json:"writableLoadBytes"`
			WritableLoadSegments     int    `json:"writableLoadSegments"`
			ConfiguredMaxStaticBytes uint64 `json:"configuredMaxStaticBytes"`
			WithinStaticLimit        bool   `json:"withinStaticLimit"`
			ConfiguredMaxStackBytes  uint64 `json:"configuredMaxStackBytes"`
			StackBoundEnforced       bool   `json:"stackBoundEnforced"`
		} `json:"nativeMemoryEvidence"`
		NativeStackEvidence struct {
			Format                     string             `json:"format"`
			CallGraphFiles             int                `json:"callGraphFiles"`
			ConfiguredMaxStackBytes    uint64             `json:"configuredMaxStackBytes"`
			MaxCompiledStackBytes      uint64             `json:"maxCompiledStackBytes"`
			WithinCompiledStackLimit   bool               `json:"withinCompiledStackLimit"`
			CompiledStackBoundEnforced bool               `json:"compiledStackBoundEnforced"`
			Entries                    []NativeStackEntry `json:"entries"`
		} `json:"nativeStackEvidence"`
	}
	if err := json.Unmarshal(reportBytes, &report); err != nil {
		t.Fatal(err)
	}
	if report.NimTarget != "2.2 --mm:arc" || !reflect.DeepEqual(report.TargetProfile, loaded.Profile) ||
		report.TargetProfileDigest != loaded.Digest || report.TargetProfileCanonical != string(loaded.Canonical) ||
		report.TargetRuntimeContract.Contract != hostedRuntimeContract() || !report.TargetRuntimeContract.Declared || !report.TargetRuntimeContract.Buildable ||
		report.TargetProfileEnforcement.Phase != "E4-managed-runtime-bounded-work" || report.TargetProfileEnforcement.BoundsEnforced ||
		len(report.TargetProfileEnforcement.Enforced) != 17 ||
		report.TargetProfileEnforcement.Arena.DynamicCapacityBytes != loaded.Profile.Memory.ArenaBytes ||
		report.TargetProfileEnforcement.Arena.MaxDynamicAllocations != loaded.Profile.Memory.MaxObjects ||
		!report.TargetProfileEnforcement.Arena.RuntimeHighWaterCounters ||
		!report.TargetProfileEnforcement.Arena.StaticMetadataIncluded ||
		report.NativeMemoryEvidence.Format != "ELF" || report.NativeMemoryEvidence.WritableLoadBytes == 0 ||
		report.NativeMemoryEvidence.WritableLoadSegments == 0 ||
		report.NativeMemoryEvidence.ConfiguredMaxStaticBytes != loaded.Profile.Memory.MaxStaticBytes ||
		!report.NativeMemoryEvidence.WithinStaticLimit ||
		report.NativeMemoryEvidence.ConfiguredMaxStackBytes != loaded.Profile.Memory.MaxStackBytes ||
		report.NativeMemoryEvidence.StackBoundEnforced ||
		report.NativeStackEvidence.Format != "GCC -fcallgraph-info=su" ||
		report.NativeStackEvidence.CallGraphFiles == 0 ||
		report.NativeStackEvidence.ConfiguredMaxStackBytes != loaded.Profile.Memory.MaxStackBytes ||
		report.NativeStackEvidence.MaxCompiledStackBytes == 0 ||
		!report.NativeStackEvidence.WithinCompiledStackLimit ||
		len(report.NativeStackEvidence.Entries) == 0 {
		t.Fatalf("embedded target profile is incomplete:\n%s", reportBytes)
	}
	if _, err := os.Stat(artifacts.FixedArenaSource); err != nil {
		t.Fatalf("fixed arena source is missing: %v", err)
	}
}

func TestFreestandingCoreRejectsRuntimeDependentSource(t *testing.T) {
	profilePath := writeTargetProfile(t, targetProfileV3JSON(freestandingRuntimeJSON))
	loaded, err := loadTargetProfile(profilePath)
	if err != nil {
		t.Fatal(err)
	}
	_, diagnostics := compileDir(filepath.Join("testdata", "reject_freestanding_runtime"), &loaded.Profile)
	formatted := formatDiagnostics(diagnostics)
	for _, want := range []string{
		"does not support package variables",
		"does not support methods",
		"expression uses runtime-dependent type string",
		"requires a constant array index",
	} {
		if !strings.Contains(formatted, want) {
			t.Fatalf("freestanding diagnostics = %q, want %q", formatted, want)
		}
	}

	_, diagnostics = BuildDirWithOptions(
		context.Background(),
		filepath.Join("testdata", "p0_core"),
		t.TempDir(),
		BuildOptions{Backend: BackendC, TargetProfilePath: profilePath},
	)
	if len(diagnostics) == 0 || !strings.Contains(formatDiagnostics(diagnostics), "freestanding core") {
		t.Fatalf("BuildDirWithOptions diagnostics = %q, want freestanding rejection", formatDiagnostics(diagnostics))
	}
}

func TestBuildDirProducesRuntimeFreeScalarObject(t *testing.T) {
	if _, err := exec.LookPath("nim"); err != nil {
		t.Skip("Nim 2.2 is not installed")
	}
	cc, err := exec.LookPath("cc")
	if err != nil {
		t.Skip("C compiler is not installed")
	}
	fixture := filepath.Join("testdata", "p0_freestanding_core")
	goBaseline := exec.Command("go", "test", "./"+filepath.ToSlash(fixture))
	goBaseline.Env = append(os.Environ(), "GOCACHE="+filepath.Join(t.TempDir(), "go-cache"))
	if output, err := goBaseline.CombinedOutput(); err != nil {
		t.Fatalf("freestanding Go baseline failed: %v\n%s", err, output)
	}
	profilePath := writeTargetProfile(t, targetProfileV3JSON(freestandingRuntimeJSON))
	outputDir := t.TempDir()
	artifacts, diagnostics := BuildDirWithOptions(
		context.Background(), fixture, outputDir,
		BuildOptions{Backend: BackendC, TargetProfilePath: profilePath},
	)
	if len(diagnostics) != 0 {
		t.Fatalf("BuildDirWithOptions diagnostics:\n%s", formatDiagnostics(diagnostics))
	}
	if artifacts.NativeObject == "" || artifacts.NativeEntry == "" || artifacts.NativeBinary != "" || artifacts.FixedArenaSource != "" || artifacts.PanicOverride == "" || artifacts.FreestandingSupport == "" || artifacts.FreestandingABI == "" || artifacts.FreestandingHeader == "" || artifacts.FreestandingABIDigest == "" || artifacts.FreestandingIR == "" || artifacts.FreestandingIRDigest == "" || artifacts.TargetProfileDigest == "" {
		t.Fatalf("freestanding artifacts are incomplete: %+v", artifacts)
	}
	for _, path := range []string{artifacts.NimSource, artifacts.ProfileReport, artifacts.NativeObject, artifacts.PanicOverride, artifacts.FreestandingSupport, artifacts.FreestandingABI, artifacts.FreestandingHeader, artifacts.FreestandingIR} {
		if _, err := os.Stat(path); err != nil {
			t.Fatalf("freestanding artifact %s: %v", path, err)
		}
	}
	nimSource, err := os.ReadFile(artifacts.NimSource)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Contains(nimSource, []byte("memory manager: none")) || !bytes.Contains(nimSource, []byte("cdecl, raises: []")) {
		t.Fatalf("freestanding Nim contract is missing:\n%s", nimSource)
	}
	reportBytes, err := os.ReadFile(artifacts.ProfileReport)
	if err != nil {
		t.Fatal(err)
	}
	var report struct {
		Profile                       string                     `json:"profile"`
		NimTarget                     string                     `json:"nimTarget"`
		NativeFreestanding            NativeFreestandingEvidence `json:"nativeFreestandingEvidence"`
		FreestandingABIManifest       string                     `json:"freestandingABIManifest"`
		FreestandingABIManifestDigest string                     `json:"freestandingABIManifestDigest"`
		FreestandingIR                FreestandingIRSummary      `json:"freestandingIR"`
		FreestandingIRArtifact        string                     `json:"freestandingIRArtifact"`
		FreestandingIRArtifactDigest  string                     `json:"freestandingIRArtifactDigest"`
		TargetProfileEnforcement      struct {
			Phase          string `json:"phase"`
			BoundsEnforced bool   `json:"boundsEnforced"`
		} `json:"targetProfileEnforcement"`
	}
	if err := json.Unmarshal(reportBytes, &report); err != nil {
		t.Fatal(err)
	}
	if report.Profile != "P0-freestanding" || report.NimTarget != "2.2 --mm:none --os:standalone" ||
		report.TargetProfileEnforcement.Phase != "F2a-typed-ir-snapshot" || report.TargetProfileEnforcement.BoundsEnforced ||
		!bytes.Contains(reportBytes, []byte("Go-equivalent fixed-width division and remainder with zero-divisor trap")) ||
		!bytes.Contains(reportBytes, []byte("Go-equivalent fixed-width shifts with negative-count trap")) ||
		!report.NativeFreestanding.RuntimeFree || report.NativeFreestanding.EntrySymbol != artifacts.NativeEntry ||
		len(report.NativeFreestanding.UndefinedSymbols) != 0 || report.NativeFreestanding.TextBytes == 0 ||
		report.NativeFreestanding.DataBytes != 0 || report.NativeFreestanding.BSSBytes != 0 ||
		report.FreestandingABIManifest != filepath.Base(artifacts.FreestandingABI) ||
		report.FreestandingABIManifestDigest != artifacts.FreestandingABIDigest ||
		report.FreestandingIRArtifact != filepath.Base(artifacts.FreestandingIR) ||
		report.FreestandingIRArtifactDigest != artifacts.FreestandingIRDigest ||
		report.FreestandingIR.Digest != artifacts.FreestandingIRDigest ||
		report.FreestandingIR.EntrySymbol != artifacts.NativeEntry {
		t.Fatalf("freestanding evidence is incomplete:\n%s", reportBytes)
	}
	irBytes, err := os.ReadFile(artifacts.FreestandingIR)
	if err != nil {
		t.Fatal(err)
	}
	var ir FreestandingIRModule
	if err := json.Unmarshal(irBytes, &ir); err != nil {
		t.Fatal(err)
	}
	if ir.Version != freestandingIRVersion || ir.Package != "freestandingcore" || ir.EntrySymbol != artifacts.NativeEntry ||
		len(ir.Types) != 2 || len(ir.Functions) != 2 || report.FreestandingIR.TypeCount != len(ir.Types) ||
		report.FreestandingIR.FunctionCount != len(ir.Functions) || report.FreestandingIR.OperationCount != 76 ||
		report.FreestandingIR.Digest != "sha256:0f94170d0f03b25ea143a3df4ac3da327ec85091756c9284890cc82e40f92843" {
		t.Fatalf("freestanding IR is incomplete (digest %s):\n%s", report.FreestandingIR.Digest, irBytes)
	}
	typesByName := make(map[string]string)
	for _, item := range ir.Types {
		typesByName[item.Name] = item.Representation
	}
	if typesByName["Word"] != "named:Word<u32>" || typesByName["Pair"] != "named:Pair<struct:{Low:named:Word<u32>;High:named:Word<u32>}>" {
		t.Fatalf("freestanding IR types = %#v", typesByName)
	}
	functionsByName := make(map[string]FreestandingIRFunction)
	for _, function := range ir.Functions {
		functionsByName[function.GoName] = function
	}
	combine, combineOK := functionsByName["combine"]
	resultFunction, resultOK := functionsByName["Result"]
	if !combineOK || !resultOK || len(combine.Parameters) != 1 || combine.Parameters[0].Type != "array:4<named:Word<u32>>" ||
		len(resultFunction.Results) != 1 || resultFunction.Results[0].Type != "named:Word<u32>" {
		t.Fatalf("freestanding IR functions = %#v", functionsByName)
	}
	wantedOperations := map[string]bool{
		"call:" + combine.Symbol: false, "for:": false, "switch:": false,
		"branch:continue:": false, "convert:named:Word<u32>": false, "index:0": false,
	}
	operationCount := 0
	for _, function := range ir.Functions {
		operationCount += len(function.Operations)
		for _, operation := range function.Operations {
			key := operation.Code + ":" + operation.Target
			if operation.Code == "index" {
				key = operation.Code + ":" + operation.Value
			}
			if _, ok := wantedOperations[key]; ok {
				wantedOperations[key] = true
			}
		}
	}
	if operationCount != report.FreestandingIR.OperationCount {
		t.Fatalf("freestanding IR operation count = %d, report = %d", operationCount, report.FreestandingIR.OperationCount)
	}
	for operation, found := range wantedOperations {
		if !found {
			t.Fatalf("freestanding IR operation %q is missing:\n%s", operation, irBytes)
		}
	}
	irSum := sha256.Sum256(irBytes)
	if got := "sha256:" + hex.EncodeToString(irSum[:]); got != artifacts.FreestandingIRDigest {
		t.Fatalf("freestanding IR digest = %q, want %q", artifacts.FreestandingIRDigest, got)
	}
	abiBytes, err := os.ReadFile(artifacts.FreestandingABI)
	if err != nil {
		t.Fatal(err)
	}
	var abi FreestandingABIManifest
	if err := json.Unmarshal(abiBytes, &abi); err != nil {
		t.Fatal(err)
	}
	if abi.Version != freestandingABIVersion || abi.TargetProfileDigest != artifacts.TargetProfileDigest ||
		abi.ObjectFormat != "ELF relocatable" || abi.Architecture != report.NativeFreestanding.Architecture ||
		abi.Runtime != (TargetRuntimeContract{Model: "freestanding", MemoryManager: "none", OperatingSystem: "none", LibC: "none", Startup: "external", Exceptions: "disabled"}) ||
		len(abi.Entries) != 1 || abi.Entries[0].GoName != "Result" || abi.Entries[0].Symbol != artifacts.NativeEntry ||
		abi.Entries[0].CallingConvention != "cdecl" || len(abi.Entries[0].Parameters) != 0 ||
		abi.Entries[0].Result != (FreestandingABIValue{GoType: "Word", NimType: "uint32", CType: "uint32_t", Bits: 32}) {
		t.Fatalf("freestanding ABI manifest is incomplete:\n%s", abiBytes)
	}
	abiSum := sha256.Sum256(abiBytes)
	if got := "sha256:" + hex.EncodeToString(abiSum[:]); got != artifacts.FreestandingABIDigest {
		t.Fatalf("freestanding ABI digest = %q, want %q", artifacts.FreestandingABIDigest, got)
	}
	header, err := os.ReadFile(artifacts.FreestandingHeader)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Contains(header, []byte("uint32_t "+artifacts.NativeEntry+"(void);")) {
		t.Fatalf("freestanding ABI header is incomplete:\n%s", header)
	}
	harnessPath := filepath.Join(outputDir, "harness.c")
	harness := fmt.Sprintf("#include <stdio.h>\n#include \"freestanding-abi.h\"\nint main(void) { printf(\"%%u\\n\", %s()); return 0; }\n", artifacts.NativeEntry)
	if err := os.WriteFile(harnessPath, []byte(harness), 0o600); err != nil {
		t.Fatal(err)
	}
	binary := filepath.Join(outputDir, "freestanding-host-check")
	link := exec.Command(cc, "-std=c11", "-Wall", "-Wextra", "-Werror", "-I", outputDir, harnessPath, artifacts.NativeObject, "-o", binary)
	if output, err := link.CombinedOutput(); err != nil {
		t.Fatalf("link freestanding host check: %v\n%s", err, output)
	}
	got, err := exec.Command(binary).CombinedOutput()
	if err != nil {
		t.Fatalf("run freestanding host check: %v\n%s", err, got)
	}
	oracle, err := os.ReadFile(filepath.Join(fixture, "oracle.txt"))
	if err != nil {
		t.Fatal(err)
	}
	if strings.TrimSpace(string(got)) != strings.TrimSpace(string(oracle)) {
		t.Fatalf("freestanding Nim object = %q, Go oracle = %q", got, oracle)
	}
}

func TestBuildDirProducesRuntimeFreeDirectCScalarObject(t *testing.T) {
	cc, err := exec.LookPath("cc")
	if err != nil {
		t.Skip("C compiler is not installed")
	}
	fixture := filepath.Join("testdata", "p0_freestanding_direct_c")
	goBaseline := exec.Command("go", "test", "./"+filepath.ToSlash(fixture))
	goBaseline.Env = append(os.Environ(), "GOCACHE="+filepath.Join(t.TempDir(), "go-cache"))
	if output, err := goBaseline.CombinedOutput(); err != nil {
		t.Fatalf("direct-C Go baseline failed: %v\n%s", err, output)
	}
	profilePath := writeTargetProfile(t, targetProfileV3JSON(freestandingRuntimeJSON))
	outputDir := t.TempDir()
	artifacts, diagnostics := BuildDirWithOptions(
		context.Background(), fixture, outputDir,
		BuildOptions{Backend: BackendDirectC, TargetProfilePath: profilePath},
	)
	if len(diagnostics) != 0 {
		t.Fatalf("BuildDirWithOptions diagnostics:\n%s", formatDiagnostics(diagnostics))
	}
	if artifacts.FreestandingCSource == "" || artifacts.FreestandingCDigest == "" || artifacts.NativeObject == "" || artifacts.NativeEntry == "" ||
		artifacts.FreestandingIR == "" || artifacts.FreestandingIRDigest == "" || artifacts.FreestandingABI == "" ||
		artifacts.FreestandingHeader == "" || artifacts.NimSource != "" || artifacts.PanicOverride != "" ||
		artifacts.FreestandingSupport != "" || artifacts.NativeBinary != "" {
		t.Fatalf("direct-C artifacts are incomplete: %+v", artifacts)
	}
	for _, path := range []string{artifacts.FreestandingCSource, artifacts.NativeObject, artifacts.ProfileReport, artifacts.FreestandingIR, artifacts.FreestandingABI, artifacts.FreestandingHeader} {
		if info, err := os.Stat(path); err != nil || info.Size() == 0 {
			t.Fatalf("direct-C artifact %s is missing or empty: %v", path, err)
		}
	}
	cSource, err := os.ReadFile(artifacts.FreestandingCSource)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Contains(cSource, []byte("Generated from freestanding-ir.json")) || bytes.Contains(cSource, []byte("Nim")) {
		t.Fatalf("direct-C source provenance is incomplete:\n%s", cSource)
	}
	cSum := sha256.Sum256(cSource)
	if got := "sha256:" + hex.EncodeToString(cSum[:]); got != artifacts.FreestandingCDigest {
		t.Fatalf("direct-C source digest = %q, want %q", artifacts.FreestandingCDigest, got)
	}
	reportBytes, err := os.ReadFile(artifacts.ProfileReport)
	if err != nil {
		t.Fatal(err)
	}
	var report struct {
		NativeBackend            string                     `json:"nativeBackend"`
		NativeFreestanding       NativeFreestandingEvidence `json:"nativeFreestandingEvidence"`
		FreestandingIR           FreestandingIRSummary      `json:"freestandingIR"`
		FreestandingIRArtifact   string                     `json:"freestandingIRArtifact"`
		FreestandingIRDigest     string                     `json:"freestandingIRArtifactDigest"`
		FreestandingCArtifact    string                     `json:"freestandingCArtifact"`
		FreestandingCDigest      string                     `json:"freestandingCArtifactDigest"`
		TargetProfileEnforcement struct {
			Phase          string `json:"phase"`
			BoundsEnforced bool   `json:"boundsEnforced"`
		} `json:"targetProfileEnforcement"`
	}
	if err := json.Unmarshal(reportBytes, &report); err != nil {
		t.Fatal(err)
	}
	if report.NativeBackend != string(BackendDirectC) || report.TargetProfileEnforcement.Phase != "F2b-direct-c-scalar-conditional" ||
		report.TargetProfileEnforcement.BoundsEnforced || !report.NativeFreestanding.RuntimeFree ||
		report.NativeFreestanding.EntrySymbol != artifacts.NativeEntry || len(report.NativeFreestanding.UndefinedSymbols) != 0 ||
		report.NativeFreestanding.DataBytes != 0 || report.NativeFreestanding.BSSBytes != 0 ||
		report.FreestandingIRArtifact != filepath.Base(artifacts.FreestandingIR) ||
		report.FreestandingIRDigest != artifacts.FreestandingIRDigest || report.FreestandingIR.Digest != artifacts.FreestandingIRDigest ||
		report.FreestandingCArtifact != filepath.Base(artifacts.FreestandingCSource) || report.FreestandingCDigest != artifacts.FreestandingCDigest ||
		report.FreestandingIR.OperationCount != 47 || report.FreestandingIR.Digest != "sha256:d319c81e4c86dc6a3b9ab4fc4526d71619c64e58cc4b7a7976afcc1aab72cf69" ||
		artifacts.FreestandingCDigest != "sha256:aab828f45ec741fb492cc396a9ae9d8e7a5d951bce6df112acf27fd504b35715" {
		t.Fatalf("direct-C report is incomplete:\n%s", reportBytes)
	}
	irBytes, err := os.ReadFile(artifacts.FreestandingIR)
	if err != nil {
		t.Fatal(err)
	}
	var ir FreestandingIRModule
	if err := json.Unmarshal(irBytes, &ir); err != nil {
		t.Fatal(err)
	}
	if len(ir.Functions) != 6 {
		t.Fatalf("direct-C executable IR is incomplete:\n%s", irBytes)
	}
	for _, function := range ir.Functions {
		if function.ReturnExpression == nil {
			t.Fatalf("direct-C function %s lacks an executable expression:\n%s", function.GoName, irBytes)
		}
	}
	harnessPath := filepath.Join(outputDir, "direct_c_harness.c")
	harness := fmt.Sprintf("#include <stdio.h>\n#include \"freestanding-abi.h\"\nint main(void) { printf(\"%%u\\n\", %s()); return 0; }\n", artifacts.NativeEntry)
	if err := os.WriteFile(harnessPath, []byte(harness), 0o600); err != nil {
		t.Fatal(err)
	}
	binary := filepath.Join(outputDir, "direct-c-host-check")
	link := exec.Command(cc, "-std=c11", "-Wall", "-Wextra", "-Werror", "-I", outputDir, harnessPath, artifacts.NativeObject, "-o", binary)
	if output, err := link.CombinedOutput(); err != nil {
		t.Fatalf("link direct-C host check: %v\n%s", err, output)
	}
	got, err := exec.Command(binary).CombinedOutput()
	if err != nil {
		t.Fatalf("run direct-C host check: %v\n%s", err, got)
	}
	oracle, err := os.ReadFile(filepath.Join(fixture, "oracle.txt"))
	if err != nil {
		t.Fatal(err)
	}
	if strings.TrimSpace(string(got)) != strings.TrimSpace(string(oracle)) {
		t.Fatalf("direct-C object = %q, Go oracle = %q", got, oracle)
	}
}

func TestBuildDirProducesRuntimeFreeDirectCBooleanObject(t *testing.T) {
	cc, err := exec.LookPath("cc")
	if err != nil {
		t.Skip("C compiler is not installed")
	}
	fixture := filepath.Join("testdata", "p0_freestanding_direct_c_bool")
	goBaseline := exec.Command("go", "test", "./"+filepath.ToSlash(fixture))
	goBaseline.Env = append(os.Environ(), "GOCACHE="+filepath.Join(t.TempDir(), "go-cache"))
	if output, err := goBaseline.CombinedOutput(); err != nil {
		t.Fatalf("direct-C boolean Go baseline failed: %v\n%s", err, output)
	}
	profilePath := writeTargetProfile(t, targetProfileV3JSON(freestandingRuntimeJSON))
	outputDir := t.TempDir()
	artifacts, diagnostics := BuildDirWithOptions(
		context.Background(), fixture, outputDir,
		BuildOptions{Backend: BackendDirectC, TargetProfilePath: profilePath},
	)
	if len(diagnostics) != 0 {
		t.Fatalf("BuildDirWithOptions diagnostics:\n%s", formatDiagnostics(diagnostics))
	}
	if artifacts.FreestandingCSource == "" || artifacts.NativeObject == "" || artifacts.FreestandingIR == "" ||
		artifacts.FreestandingABI == "" || artifacts.FreestandingHeader == "" || artifacts.NimSource != "" {
		t.Fatalf("direct-C boolean artifacts are incomplete: %+v", artifacts)
	}
	for _, path := range []string{artifacts.FreestandingCSource, artifacts.NativeObject, artifacts.ProfileReport, artifacts.FreestandingIR, artifacts.FreestandingABI, artifacts.FreestandingHeader} {
		if info, err := os.Stat(path); err != nil || info.Size() == 0 {
			t.Fatalf("direct-C boolean artifact %s is missing or empty: %v", path, err)
		}
	}

	abiBytes, err := os.ReadFile(artifacts.FreestandingABI)
	if err != nil {
		t.Fatal(err)
	}
	var abi FreestandingABIManifest
	if err := json.Unmarshal(abiBytes, &abi); err != nil {
		t.Fatal(err)
	}
	if len(abi.Entries) != 1 || abi.Entries[0].Result != (FreestandingABIValue{GoType: "bool", NimType: "bool", CType: "uint8_t", Bits: 8}) {
		t.Fatalf("direct-C boolean ABI is incomplete:\n%s", abiBytes)
	}
	header, err := os.ReadFile(artifacts.FreestandingHeader)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Contains(header, []byte("uint8_t "+artifacts.NativeEntry+"(void);")) {
		t.Fatalf("direct-C boolean header is incomplete:\n%s", header)
	}
	reportBytes, err := os.ReadFile(artifacts.ProfileReport)
	if err != nil {
		t.Fatal(err)
	}
	var report struct {
		NativeFreestanding NativeFreestandingEvidence `json:"nativeFreestandingEvidence"`
		FreestandingIR     FreestandingIRSummary      `json:"freestandingIR"`
	}
	if err := json.Unmarshal(reportBytes, &report); err != nil {
		t.Fatal(err)
	}
	if !report.NativeFreestanding.RuntimeFree || len(report.NativeFreestanding.UndefinedSymbols) != 0 ||
		report.NativeFreestanding.DataBytes != 0 || report.NativeFreestanding.BSSBytes != 0 ||
		report.FreestandingIR.TypeCount != 1 || report.FreestandingIR.FunctionCount != 15 ||
		report.FreestandingIR.OperationCount != 104 ||
		report.FreestandingIR.Digest != "sha256:221744002a665e95010305c67ceb9dca3b78264aadea9201ea920da32a1ff70c" ||
		artifacts.FreestandingCDigest != "sha256:a51f902cd3f1cb349aa86e8b7effcedb1655056a939428abf2b71e0b0e6a691e" {
		t.Fatalf("direct-C boolean report is incomplete:\n%s", reportBytes)
	}

	harnessPath := filepath.Join(outputDir, "direct_c_bool_harness.c")
	harness := fmt.Sprintf("#include <stdio.h>\n#include \"freestanding-abi.h\"\nint main(void) { printf(\"%%u\\n\", (unsigned)%s()); return 0; }\n", artifacts.NativeEntry)
	if err := os.WriteFile(harnessPath, []byte(harness), 0o600); err != nil {
		t.Fatal(err)
	}
	binary := filepath.Join(outputDir, "direct-c-bool-host-check")
	link := exec.Command(cc, "-std=c11", "-Wall", "-Wextra", "-Werror", "-I", outputDir, harnessPath, artifacts.NativeObject, "-o", binary)
	if output, err := link.CombinedOutput(); err != nil {
		t.Fatalf("link direct-C boolean host check: %v\n%s", err, output)
	}
	got, err := exec.Command(binary).CombinedOutput()
	if err != nil {
		t.Fatalf("run direct-C boolean host check: %v\n%s", err, got)
	}
	if strings.TrimSpace(string(got)) != "1" {
		t.Fatalf("direct-C boolean object = %q, Go oracle = 1", got)
	}
}

func TestBuildDirProducesRuntimeFreeDirectCSignedObject(t *testing.T) {
	cc, err := exec.LookPath("cc")
	if err != nil {
		t.Skip("C compiler is not installed")
	}
	fixture := filepath.Join("testdata", "p0_freestanding_direct_c_signed")
	goBaseline := exec.Command("go", "test", "./"+filepath.ToSlash(fixture))
	goBaseline.Env = append(os.Environ(), "GOCACHE="+filepath.Join(t.TempDir(), "go-cache"))
	if output, err := goBaseline.CombinedOutput(); err != nil {
		t.Fatalf("direct-C signed Go baseline failed: %v\n%s", err, output)
	}
	profilePath := writeTargetProfile(t, targetProfileV3JSON(freestandingRuntimeJSON))
	outputDir := t.TempDir()
	artifacts, diagnostics := BuildDirWithOptions(
		context.Background(), fixture, outputDir,
		BuildOptions{Backend: BackendDirectC, TargetProfilePath: profilePath},
	)
	if len(diagnostics) != 0 {
		t.Fatalf("BuildDirWithOptions diagnostics:\n%s", formatDiagnostics(diagnostics))
	}
	cSource, err := os.ReadFile(artifacts.FreestandingCSource)
	if err != nil {
		t.Fatal(err)
	}
	for _, marker := range [][]byte{[]byte("go_i8_from_bits"), []byte("go_i16_from_bits"), []byte("go_i32_from_bits"), []byte("go_i64_from_bits"), []byte("go_signed_div_bits"), []byte("go_signed_rem_bits"), []byte("go_unsigned_div_bits"), []byte("go_unsigned_rem_bits"), []byte("go_shift_count_bits"), []byte("go_shl_bits"), []byte("go_shr_bits")} {
		if !bytes.Contains(cSource, marker) {
			t.Fatalf("direct-C signed source lacks %q:\n%s", marker, cSource)
		}
	}
	reportBytes, err := os.ReadFile(artifacts.ProfileReport)
	if err != nil {
		t.Fatal(err)
	}
	var report struct {
		NativeFreestanding NativeFreestandingEvidence `json:"nativeFreestandingEvidence"`
		FreestandingIR     FreestandingIRSummary      `json:"freestandingIR"`
	}
	if err := json.Unmarshal(reportBytes, &report); err != nil {
		t.Fatal(err)
	}
	if !report.NativeFreestanding.RuntimeFree || len(report.NativeFreestanding.UndefinedSymbols) != 0 ||
		report.NativeFreestanding.DataBytes != 0 || report.NativeFreestanding.BSSBytes != 0 ||
		!bytes.Contains(reportBytes, []byte("Go-equivalent fixed-width division and remainder with zero-divisor trap")) ||
		!bytes.Contains(reportBytes, []byte("Go-equivalent fixed-width shifts with negative-count trap")) ||
		report.FreestandingIR.TypeCount != 1 || report.FreestandingIR.FunctionCount != 20 ||
		report.FreestandingIR.OperationCount != 144 ||
		report.FreestandingIR.Digest != "sha256:3f1cb516d03f7ee9a7f99eba0b9db5da367aee78179c2ad13b2658bf77ba8c9d" ||
		artifacts.FreestandingCDigest != "sha256:9a33bfbfe8781b529d0d48478eea1f62a0f00398425a189417a5e361af537125" {
		t.Fatalf("direct-C signed report is incomplete:\n%s", reportBytes)
	}
	abiBytes, err := os.ReadFile(artifacts.FreestandingABI)
	if err != nil {
		t.Fatal(err)
	}
	var abi FreestandingABIManifest
	if err := json.Unmarshal(abiBytes, &abi); err != nil {
		t.Fatal(err)
	}
	if len(abi.Entries) != 1 || abi.Entries[0].Result != (FreestandingABIValue{GoType: "int64", NimType: "int64", CType: "int64_t", Bits: 64, Signed: true}) {
		t.Fatalf("direct-C signed ABI is incomplete:\n%s", abiBytes)
	}
	harnessPath := filepath.Join(outputDir, "direct_c_signed_harness.c")
	harness := fmt.Sprintf("#include <stdio.h>\n#include \"freestanding-abi.h\"\nint main(void) { printf(\"%%lld\\n\", (long long)%s()); return 0; }\n", artifacts.NativeEntry)
	if err := os.WriteFile(harnessPath, []byte(harness), 0o600); err != nil {
		t.Fatal(err)
	}
	binary := filepath.Join(outputDir, "direct-c-signed-host-check")
	link := exec.Command(cc, "-std=c11", "-Wall", "-Wextra", "-Werror", "-I", outputDir, harnessPath, artifacts.NativeObject, "-o", binary)
	if output, err := link.CombinedOutput(); err != nil {
		t.Fatalf("link direct-C signed host check: %v\n%s", err, output)
	}
	got, err := exec.Command(binary).CombinedOutput()
	if err != nil {
		t.Fatalf("run direct-C signed host check: %v\n%s", err, got)
	}
	if strings.TrimSpace(string(got)) != "97553" {
		t.Fatalf("direct-C signed object = %q, Go oracle = 97553", got)
	}
}

func TestBuildDirProducesRuntimeFreeDirectCLocalStatementsObject(t *testing.T) {
	fixture := filepath.Join("testdata", "p0_freestanding_direct_c_locals")
	profilePath := writeTargetProfile(t, targetProfileV3JSON(freestandingRuntimeJSON))
	outputDir := t.TempDir()
	artifacts, diagnostics := BuildDirWithOptions(
		context.Background(), fixture, outputDir,
		BuildOptions{Backend: BackendDirectC, TargetProfilePath: profilePath},
	)
	if len(diagnostics) != 0 {
		t.Fatalf("BuildDirWithOptions diagnostics:\n%s", formatDiagnostics(diagnostics))
	}
	irBytes, err := os.ReadFile(artifacts.FreestandingIR)
	if err != nil {
		t.Fatal(err)
	}
	var ir FreestandingIRModule
	if err := json.Unmarshal(irBytes, &ir); err != nil {
		t.Fatal(err)
	}
	if ir.Version != freestandingIRVersion || len(ir.Types) != 1 || len(ir.Functions) != 2 {
		t.Fatalf("local-statement IR shape is incomplete:\n%s", irBytes)
	}
	functions := make(map[string]FreestandingIRFunction, len(ir.Functions))
	for _, function := range ir.Functions {
		functions[function.GoName] = function
	}
	result := functions["Result"]
	if result.ReturnExpression != nil || len(result.Body) != 4 {
		t.Fatalf("Result structured body is incomplete: %#v", result)
	}
	wantCodes := []string{"declare", "declare", "assign", "return"}
	for index, statement := range result.Body {
		if statement.Code != wantCodes[index] || statement.Expression == nil && index != 0 {
			t.Fatalf("Result statement %d = %#v, want code %s", index, statement, wantCodes[index])
		}
	}
	if result.Body[0].Name != "result" || result.Body[0].Type != "named:Acc<i32>" || result.Body[0].Expression != nil ||
		result.Body[1].Name != "next" || result.Body[1].Type != "named:Acc<i32>" || result.Body[1].Expression.Code != "call" ||
		result.Body[2].Name != "result" || result.Body[2].Type != "named:Acc<i32>" || result.Body[2].Expression.Code != "binary" ||
		result.Body[3].Name != "" || result.Body[3].Type != "" || result.Body[3].Expression.Code != "convert" {
		t.Fatalf("Result structured statement details are incomplete: %#v", result.Body)
	}
	if functions["step"].ReturnExpression == nil || len(functions["step"].Body) != 0 {
		t.Fatalf("step compact expression form changed: %#v", functions["step"])
	}
	reportBytes, err := os.ReadFile(artifacts.ProfileReport)
	if err != nil {
		t.Fatal(err)
	}
	var report struct {
		NativeFreestanding       NativeFreestandingEvidence `json:"nativeFreestandingEvidence"`
		FreestandingIR           FreestandingIRSummary      `json:"freestandingIR"`
		TargetProfileEnforcement struct {
			Phase string `json:"phase"`
		} `json:"targetProfileEnforcement"`
	}
	if err := json.Unmarshal(reportBytes, &report); err != nil {
		t.Fatal(err)
	}
	if report.TargetProfileEnforcement.Phase != "F2b-direct-c-scalar-conditional" ||
		!report.NativeFreestanding.RuntimeFree || len(report.NativeFreestanding.UndefinedSymbols) != 0 ||
		report.NativeFreestanding.DataBytes != 0 || report.NativeFreestanding.BSSBytes != 0 ||
		report.FreestandingIR.OperationCount != 14 ||
		report.FreestandingIR.Digest != "sha256:ab3398fc067b4363a5a7d67a42f7a29284c6578974552e5a67ebab9b02a5b402" ||
		artifacts.FreestandingCDigest != "sha256:738d858c31608ef9cb7995881d7f96fd77e4a98770a8d47e45b2fe1483051e55" {
		t.Fatalf("local-statement report is incomplete:\n%s", reportBytes)
	}
	cSource, err := os.ReadFile(artifacts.FreestandingCSource)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Contains(cSource, []byte("int32_t l0")) || !bytes.Contains(cSource, []byte("int32_t l1")) ||
		!bytes.Contains(cSource, []byte("go_i32_from_bits")) || bytes.Contains(cSource, []byte("go_i8_from_bits")) ||
		bytes.Contains(cSource, []byte("go_i16_from_bits")) || bytes.Contains(cSource, []byte("go_i64_from_bits")) {
		t.Fatalf("local-statement C declarations are missing:\n%s", cSource)
	}
}

func TestBuildDirProducesRuntimeFreeDirectCConditionalObject(t *testing.T) {
	fixture := filepath.Join("testdata", "p0_freestanding_direct_c_if")
	profilePath := writeTargetProfile(t, targetProfileV3JSON(freestandingRuntimeJSON))
	outputDir := t.TempDir()
	artifacts, diagnostics := BuildDirWithOptions(
		context.Background(), fixture, outputDir,
		BuildOptions{Backend: BackendDirectC, TargetProfilePath: profilePath},
	)
	if len(diagnostics) != 0 {
		t.Fatalf("BuildDirWithOptions diagnostics:\n%s", formatDiagnostics(diagnostics))
	}
	irBytes, err := os.ReadFile(artifacts.FreestandingIR)
	if err != nil {
		t.Fatal(err)
	}
	var ir FreestandingIRModule
	if err := json.Unmarshal(irBytes, &ir); err != nil {
		t.Fatal(err)
	}
	if ir.Version != freestandingIRVersion || len(ir.Types) != 1 || len(ir.Functions) != 3 {
		t.Fatalf("conditional IR shape is incomplete:\n%s", irBytes)
	}
	functions := make(map[string]FreestandingIRFunction, len(ir.Functions))
	for _, function := range ir.Functions {
		functions[function.GoName] = function
	}
	adjust := functions["adjust"]
	if adjust.ReturnExpression != nil || len(adjust.Body) != 3 || adjust.Body[1].Code != "if" ||
		adjust.Body[1].Condition == nil || adjust.Body[1].Condition.Code != "variable" ||
		len(adjust.Body[1].Then) != 1 || adjust.Body[1].Then[0].Code != "assign" ||
		len(adjust.Body[1].Else) != 1 || adjust.Body[1].Else[0].Code != "assign" {
		t.Fatalf("adjust conditional body is incomplete: %#v", adjust.Body)
	}
	clamp := functions["clampPositive"]
	if clamp.ReturnExpression != nil || len(clamp.Body) != 3 || clamp.Body[1].Code != "if" ||
		clamp.Body[1].Condition == nil || clamp.Body[1].Condition.Code != "binary" ||
		len(clamp.Body[1].Then) != 1 || len(clamp.Body[1].Else) != 0 {
		t.Fatalf("clamp conditional body is incomplete: %#v", clamp.Body)
	}
	reportBytes, err := os.ReadFile(artifacts.ProfileReport)
	if err != nil {
		t.Fatal(err)
	}
	var report struct {
		NativeFreestanding       NativeFreestandingEvidence `json:"nativeFreestandingEvidence"`
		FreestandingIR           FreestandingIRSummary      `json:"freestandingIR"`
		TargetProfileEnforcement struct {
			Phase string `json:"phase"`
		} `json:"targetProfileEnforcement"`
	}
	if err := json.Unmarshal(reportBytes, &report); err != nil {
		t.Fatal(err)
	}
	if report.TargetProfileEnforcement.Phase != "F2b-direct-c-scalar-conditional" ||
		!report.NativeFreestanding.RuntimeFree || len(report.NativeFreestanding.UndefinedSymbols) != 0 ||
		report.NativeFreestanding.DataBytes != 0 || report.NativeFreestanding.BSSBytes != 0 ||
		report.FreestandingIR.OperationCount != 32 ||
		report.FreestandingIR.Digest != "sha256:b20fa6cc015e07c81d0d06c1633b927f01991d2d8604392ca977793a7c1bfd25" ||
		artifacts.FreestandingCDigest != "sha256:02f72c3dcf5c119adb5dfcb5f6e009274d9f9ca4affef9009a658490732971b2" {
		t.Fatalf("conditional report is incomplete:\n%s", reportBytes)
	}
	cSource, err := os.ReadFile(artifacts.FreestandingCSource)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Contains(cSource, []byte("  if ((")) || !bytes.Contains(cSource, []byte(" else {")) {
		t.Fatalf("conditional C branches are missing:\n%s", cSource)
	}
}

func TestFreestandingDirectCMatchesGeneratedNimObject(t *testing.T) {
	if _, err := exec.LookPath("nim"); err != nil {
		t.Skip("Nim 2.2 is not installed")
	}
	cc, err := exec.LookPath("cc")
	if err != nil {
		t.Skip("C compiler is not installed")
	}
	fixtures := []struct {
		name string
		path string
	}{
		{name: "UnsignedScalar", path: filepath.Join("testdata", "p0_freestanding_direct_c")},
		{name: "BooleanComparison", path: filepath.Join("testdata", "p0_freestanding_direct_c_bool")},
		{name: "Conditional", path: filepath.Join("testdata", "p0_freestanding_direct_c_if")},
		{name: "SignedScalar", path: filepath.Join("testdata", "p0_freestanding_direct_c_signed")},
		{name: "LocalStatements", path: filepath.Join("testdata", "p0_freestanding_direct_c_locals")},
	}
	for _, fixture := range fixtures {
		t.Run(fixture.name, func(t *testing.T) {
			profilePath := writeTargetProfile(t, targetProfileV3JSON(freestandingRuntimeJSON))
			directArtifacts, diagnostics := BuildDirWithOptions(
				context.Background(), fixture.path, t.TempDir(),
				BuildOptions{Backend: BackendDirectC, TargetProfilePath: profilePath},
			)
			if len(diagnostics) != 0 {
				t.Fatalf("direct-C diagnostics:\n%s", formatDiagnostics(diagnostics))
			}
			nimArtifacts, diagnostics := BuildDirWithOptions(
				context.Background(), fixture.path, t.TempDir(),
				BuildOptions{Backend: BackendC, TargetProfilePath: profilePath},
			)
			if len(diagnostics) != 0 {
				t.Fatalf("generated-Nim diagnostics:\n%s", formatDiagnostics(diagnostics))
			}
			oracle, err := os.ReadFile(filepath.Join(fixture.path, "oracle.txt"))
			if err != nil {
				t.Fatal(err)
			}
			want := strings.TrimSpace(string(oracle))
			for backend, artifacts := range map[string]Artifacts{"direct-C": directArtifacts, "generated-Nim": nimArtifacts} {
				outputDir := filepath.Dir(artifacts.NativeObject)
				harnessPath := filepath.Join(outputDir, "triple_equality_harness.c")
				harness := fmt.Sprintf("#include <stdio.h>\n#include \"freestanding-abi.h\"\nint main(void) { printf(\"%%llu\\n\", (unsigned long long)%s()); return 0; }\n", artifacts.NativeEntry)
				if err := os.WriteFile(harnessPath, []byte(harness), 0o600); err != nil {
					t.Fatal(err)
				}
				binary := filepath.Join(outputDir, "triple-equality-check")
				link := exec.Command(cc, "-std=c11", "-Wall", "-Wextra", "-Werror", "-I", outputDir, harnessPath, artifacts.NativeObject, "-o", binary)
				if output, err := link.CombinedOutput(); err != nil {
					t.Fatalf("link %s equality check: %v\n%s", backend, err, output)
				}
				got, err := exec.Command(binary).CombinedOutput()
				if err != nil {
					t.Fatalf("run %s equality check: %v\n%s", backend, err, got)
				}
				if strings.TrimSpace(string(got)) != want {
					t.Fatalf("%s object = %q, handwritten Go oracle = %q", backend, got, want)
				}
			}
		})
	}
}

func TestDirectCBackendFailsClosedOutsideScalarStatementSubset(t *testing.T) {
	profilePath := writeTargetProfile(t, targetProfileV3JSON(freestandingRuntimeJSON))
	_, diagnostics := BuildDirWithOptions(
		context.Background(), filepath.Join("testdata", "p0_freestanding_core"), t.TempDir(),
		BuildOptions{Backend: BackendDirectC, TargetProfilePath: profilePath},
	)
	if len(diagnostics) == 0 || !strings.Contains(formatDiagnostics(diagnostics), "must contain exactly one executable single-return expression or scalar statement body") {
		t.Fatalf("direct-C structured-body diagnostics = %q", formatDiagnostics(diagnostics))
	}
	_, diagnostics = BuildDirWithOptions(
		context.Background(), filepath.Join("testdata", "reject_freestanding_direct_c_if_init"), t.TempDir(),
		BuildOptions{Backend: BackendDirectC, TargetProfilePath: profilePath},
	)
	if len(diagnostics) == 0 || !strings.Contains(formatDiagnostics(diagnostics), "code block is unsupported") {
		t.Fatalf("direct-C if-initializer diagnostics = %q", formatDiagnostics(diagnostics))
	}
	_, diagnostics = BuildDir(context.Background(), filepath.Join("testdata", "p0_core"), t.TempDir(), BackendDirectC)
	if len(diagnostics) == 0 || !strings.Contains(formatDiagnostics(diagnostics), "requires a freestanding target profile") {
		t.Fatalf("direct-C hosted diagnostics = %q", formatDiagnostics(diagnostics))
	}
}

func TestFreestandingDirectCNativeSafety(t *testing.T) {
	fixtures := []struct {
		name     string
		path     string
		expected string
	}{
		{name: "UnsignedScalar", path: filepath.Join("testdata", "p0_freestanding_direct_c"), expected: "682u"},
		{name: "BooleanComparison", path: filepath.Join("testdata", "p0_freestanding_direct_c_bool"), expected: "1u"},
		{name: "Conditional", path: filepath.Join("testdata", "p0_freestanding_direct_c_if"), expected: "177"},
		{name: "SignedScalar", path: filepath.Join("testdata", "p0_freestanding_direct_c_signed"), expected: "97553"},
		{name: "LocalStatements", path: filepath.Join("testdata", "p0_freestanding_direct_c_locals"), expected: "15"},
	}
	for _, fixture := range fixtures {
		t.Run(fixture.name, func(t *testing.T) {
			runFreestandingDirectCNativeSafety(t, fixture.path, fixture.expected)
		})
	}
}

func runFreestandingDirectCNativeSafety(t *testing.T, fixture, expected string) {
	t.Helper()
	cc, err := exec.LookPath("cc")
	if err != nil {
		t.Skip("C compiler is not installed")
	}
	profilePath := writeTargetProfile(t, targetProfileV3JSON(freestandingRuntimeJSON))
	temp := t.TempDir()
	artifacts, diagnostics := BuildDirWithOptions(
		context.Background(), fixture, temp,
		BuildOptions{Backend: BackendDirectC, TargetProfilePath: profilePath},
	)
	if len(diagnostics) != 0 {
		t.Fatalf("BuildDirWithOptions diagnostics:\n%s", formatDiagnostics(diagnostics))
	}
	harnessPath := filepath.Join(temp, "direct_c_safety_harness.c")
	harness := fmt.Sprintf("#include \"freestanding-abi.h\"\nint main(void) { return %s() == %s ? 0 : 1; }\n", artifacts.NativeEntry, expected)
	if err := os.WriteFile(harnessPath, []byte(harness), 0o600); err != nil {
		t.Fatal(err)
	}

	t.Run("Valgrind", func(t *testing.T) {
		if _, err := exec.LookPath("valgrind"); err != nil {
			t.Skip("Valgrind is not installed")
		}
		binary := filepath.Join(temp, "direct_c_valgrind")
		link := exec.Command(cc, "-std=c11", "-Wall", "-Wextra", "-Werror", "-I", temp, harnessPath, artifacts.NativeObject, "-o", binary)
		if output, err := link.CombinedOutput(); err != nil {
			t.Fatalf("link direct-C Valgrind target: %v\n%s", err, output)
		}
		check := exec.Command("valgrind", "--quiet", "--error-exitcode=99", "--leak-check=full", "--show-leak-kinds=definite", binary)
		if output, err := check.CombinedOutput(); err != nil {
			t.Fatalf("Valgrind rejected direct-C core: %v\n%s", err, output)
		}
	})

	t.Run("ASan", func(t *testing.T) {
		gcc, err := exec.LookPath("gcc")
		if err != nil {
			t.Skip("GCC AddressSanitizer is not available")
		}
		binary := buildDirectCSanitizerBinary(t, artifacts, harnessPath, gcc, "address")
		command := exec.Command(binary)
		command.Env = append(os.Environ(), "ASAN_OPTIONS=detect_leaks=0:halt_on_error=1")
		if output, err := command.CombinedOutput(); err != nil {
			t.Fatalf("ASan rejected direct-C core: %v\n%s", err, output)
		}
	})

	t.Run("LSan", func(t *testing.T) {
		if os.Getenv("GO_TO_NIM_SKIP_LSAN") == "1" {
			t.Skip("LSan is separated from the instrumentation run")
		}
		clang, err := exec.LookPath("clang")
		if err != nil {
			t.Skip("Clang LeakSanitizer is not available")
		}
		binary := buildDirectCSanitizerBinary(t, artifacts, harnessPath, clang, "leak")
		if detail, err := runLeakSanitizer(binary, filepath.Join(temp, "direct-c-lsan-report")); err != nil {
			if strings.Contains(string(detail), "LeakSanitizer does not work under ptrace") {
				t.Skip("LSan does not work under ptrace for direct-C core")
			}
			t.Fatalf("LSan rejected direct-C core: %v\n%s", err, detail)
		}
	})

	t.Run("UBSan", func(t *testing.T) {
		clang, err := exec.LookPath("clang")
		if err != nil {
			t.Skip("Clang UndefinedBehaviorSanitizer is not available")
		}
		binary := buildDirectCSanitizerBinary(t, artifacts, harnessPath, clang, "undefined")
		command := exec.Command(binary)
		command.Env = append(os.Environ(), "UBSAN_OPTIONS=halt_on_error=1:print_stacktrace=1")
		if output, err := command.CombinedOutput(); err != nil {
			t.Fatalf("UBSan rejected direct-C core: %v\n%s", err, output)
		}
	})
}

func buildDirectCSanitizerBinary(t *testing.T, artifacts Artifacts, harnessPath, compilerPath, sanitizer string) string {
	t.Helper()
	binary := filepath.Join(t.TempDir(), "direct_c_"+sanitizer)
	arguments := []string{
		"-std=c11", "-ffreestanding", "-fno-builtin", "-fno-stack-protector", "-fno-omit-frame-pointer",
		"-Wall", "-Wextra", "-Werror", "-I", filepath.Dir(artifacts.FreestandingHeader), "-fsanitize=" + sanitizer,
	}
	if sanitizer == "undefined" {
		arguments = append(arguments, "-fno-sanitize-recover=all")
	}
	arguments = append(arguments, harnessPath, artifacts.FreestandingCSource, "-o", binary)
	build := exec.Command(compilerPath, arguments...)
	if output, err := build.CombinedOutput(); err != nil {
		t.Fatalf("build direct-C %s target: %v\n%s", sanitizer, err, output)
	}
	return binary
}

func TestFreestandingCoreNativeSafety(t *testing.T) {
	if _, err := exec.LookPath("nim"); err != nil {
		t.Skip("Nim 2.2 is not installed")
	}
	cc, err := exec.LookPath("cc")
	if err != nil {
		t.Skip("C compiler is not installed")
	}
	profilePath := writeTargetProfile(t, targetProfileV3JSON(freestandingRuntimeJSON))
	temp := t.TempDir()
	artifacts, diagnostics := BuildDirWithOptions(
		context.Background(), filepath.Join("testdata", "p0_freestanding_core"), temp,
		BuildOptions{Backend: BackendC, TargetProfilePath: profilePath},
	)
	if len(diagnostics) != 0 {
		t.Fatalf("BuildDirWithOptions diagnostics:\n%s", formatDiagnostics(diagnostics))
	}
	harnessPath := filepath.Join(temp, "safety_harness.c")
	harness := fmt.Sprintf("#include \"freestanding-abi.h\"\nint main(void) { return %s() == 191u ? 0 : 1; }\n", artifacts.NativeEntry)
	if err := os.WriteFile(harnessPath, []byte(harness), 0o600); err != nil {
		t.Fatal(err)
	}

	t.Run("Valgrind", func(t *testing.T) {
		if _, err := exec.LookPath("valgrind"); err != nil {
			t.Skip("Valgrind is not installed")
		}
		binary := filepath.Join(temp, "freestanding_valgrind")
		link := exec.Command(cc, "-std=c11", "-Wall", "-Wextra", "-Werror", "-I", temp, harnessPath, artifacts.NativeObject, "-o", binary)
		if output, err := link.CombinedOutput(); err != nil {
			t.Fatalf("link Valgrind target: %v\n%s", err, output)
		}
		check := exec.Command("valgrind", "--quiet", "--error-exitcode=99", "--leak-check=full", "--show-leak-kinds=definite", binary)
		if output, err := check.CombinedOutput(); err != nil {
			t.Fatalf("Valgrind rejected freestanding core: %v\n%s", err, output)
		}
	})

	t.Run("ASan", func(t *testing.T) {
		gcc, err := exec.LookPath("gcc")
		if err != nil {
			t.Skip("GCC AddressSanitizer is not available")
		}
		binary := buildFreestandingSanitizerBinary(t, artifacts, harnessPath, gcc, "", "address")
		command := exec.Command(binary)
		command.Env = append(os.Environ(), "ASAN_OPTIONS=detect_leaks=0:halt_on_error=1")
		if output, err := command.CombinedOutput(); err != nil {
			t.Fatalf("ASan rejected freestanding core: %v\n%s", err, output)
		}
	})

	t.Run("LSan", func(t *testing.T) {
		if os.Getenv("GO_TO_NIM_SKIP_LSAN") == "1" {
			t.Skip("LSan is separated from the instrumentation run")
		}
		clang, err := exec.LookPath("clang")
		if err != nil {
			t.Skip("Clang LeakSanitizer is not available")
		}
		binary := buildFreestandingSanitizerBinary(t, artifacts, harnessPath, clang, "clang", "leak")
		if detail, err := runLeakSanitizer(binary, filepath.Join(temp, "freestanding-lsan-report")); err != nil {
			if strings.Contains(string(detail), "LeakSanitizer does not work under ptrace") {
				t.Skip("LSan does not work under ptrace for freestanding core")
			}
			t.Fatalf("LSan rejected freestanding core: %v\n%s", err, detail)
		}
	})

	t.Run("UBSan", func(t *testing.T) {
		clang, err := exec.LookPath("clang")
		if err != nil {
			t.Skip("Clang UndefinedBehaviorSanitizer is not available")
		}
		binary := buildFreestandingSanitizerBinary(t, artifacts, harnessPath, clang, "clang", "undefined")
		command := exec.Command(binary)
		command.Env = append(os.Environ(), "UBSAN_OPTIONS=halt_on_error=1:print_stacktrace=1")
		if output, err := command.CombinedOutput(); err != nil {
			t.Fatalf("UBSan rejected freestanding core: %v\n%s", err, output)
		}
	})
}

func buildFreestandingSanitizerBinary(t *testing.T, artifacts Artifacts, harnessPath, compilerPath, nimCompiler, sanitizer string) string {
	t.Helper()
	cache := filepath.Join(t.TempDir(), "nimcache")
	options := []string{"c"}
	if nimCompiler != "" {
		options = append(options, "--cc:"+nimCompiler)
	}
	options = append(options,
		"--noLinking:on", "--noMain:on", "--mm:none", "--os:standalone", "--cpu:amd64",
		"--exceptions:goto", "--panics:on", "--checks:off", "--stackTrace:off", "--lineTrace:off", "--threads:off",
		"--hints:off", "--warnings:off", "--passC:-ffreestanding", "--passC:-fno-builtin", "--passC:-fno-stack-protector",
		"--passC:-fsanitize="+sanitizer, "--passC:-fno-omit-frame-pointer", "--nimcache:"+cache, artifacts.NimSource,
	)
	build := exec.Command("nim", options...)
	if output, err := build.CombinedOutput(); err != nil {
		t.Fatalf("build freestanding %s object: %v\n%s", sanitizer, err, output)
	}
	moduleObject, err := findFreestandingModuleObject(cache, filepath.Base(artifacts.NimSource))
	if err != nil {
		t.Fatal(err)
	}
	binary := filepath.Join(t.TempDir(), "freestanding_"+sanitizer)
	linkArgs := []string{
		"-std=c11", "-ffreestanding", "-fno-builtin", "-fno-stack-protector", "-fno-omit-frame-pointer",
		"-Wall", "-Wextra", "-Werror", "-I", filepath.Dir(artifacts.FreestandingHeader), "-fsanitize=" + sanitizer,
	}
	if sanitizer == "undefined" {
		linkArgs = append(linkArgs, "-fno-sanitize-recover=all")
	}
	linkArgs = append(linkArgs, harnessPath, moduleObject, artifacts.FreestandingSupport, "-o", binary)
	link := exec.Command(compilerPath, linkArgs...)
	if output, err := link.CombinedOutput(); err != nil {
		t.Fatalf("link freestanding %s target: %v\n%s", sanitizer, err, output)
	}
	return binary
}

func TestTargetProfileExamplesRemainValid(t *testing.T) {
	for _, test := range []struct {
		path  string
		model string
	}{
		{filepath.Join("..", "..", "examples", "embedded-target-profile.json"), "hosted"},
		{filepath.Join("..", "..", "examples", "freestanding-target-profile.json"), "freestanding"},
	} {
		loaded, err := loadTargetProfile(test.path)
		if err != nil {
			t.Fatalf("load %s: %v", test.path, err)
		}
		if loaded.Profile.Version != runtimeTargetProfileVersion || loaded.Profile.effectiveRuntimeContract().Model != test.model {
			t.Fatalf("%s runtime = %#v", test.path, loaded.Profile.effectiveRuntimeContract())
		}
	}
}

func TestBuildDirRejectsCompiledStackOverProfile(t *testing.T) {
	if _, err := exec.LookPath("nim"); err != nil {
		t.Skip("Nim 2.2 is not installed")
	}
	profilePath := writeTargetProfile(t, strings.Replace(validTargetProfileJSON, `"maxStackBytes": 65536`, `"maxStackBytes": 1`, 1))
	_, diagnostics := BuildDirWithOptions(
		context.Background(),
		filepath.Join("testdata", "p0_core"),
		t.TempDir(),
		BuildOptions{Backend: BackendC, TargetProfilePath: profilePath},
	)
	want := "stack bytes, exceeding target memory.maxStackBytes 1"
	if len(diagnostics) == 0 || !strings.Contains(formatDiagnostics(diagnostics), want) {
		t.Fatalf("BuildDirWithOptions diagnostics = %q, want %q", formatDiagnostics(diagnostics), want)
	}
}

func TestBuildDirMeasuresPublicABIAdapterStack(t *testing.T) {
	if _, err := exec.LookPath("nim"); err != nil {
		t.Skip("Nim 2.2 is not installed")
	}
	profilePath := writeTargetProfile(t, validTargetProfileJSON)
	artifacts, diagnostics := BuildDirWithOptions(
		context.Background(),
		filepath.Join("testdata", "p1_handle"),
		t.TempDir(),
		BuildOptions{Backend: BackendC, TargetProfilePath: profilePath},
	)
	if len(diagnostics) != 0 {
		t.Fatalf("BuildDirWithOptions diagnostics:\n%s", formatDiagnostics(diagnostics))
	}
	content, err := os.ReadFile(artifacts.ProfileReport)
	if err != nil {
		t.Fatal(err)
	}
	var report struct {
		NativeStackEvidence NativeStackEvidence `json:"nativeStackEvidence"`
	}
	if err := json.Unmarshal(content, &report); err != nil {
		t.Fatal(err)
	}
	found := make(map[string]bool)
	for _, entry := range report.NativeStackEvidence.Entries {
		if strings.HasPrefix(entry.Function, "C ABI ") && entry.CompiledStackBytes != 0 {
			found[entry.NativeSymbol] = true
		}
	}
	for _, symbol := range []string{"gtn_new_counter", "gtn_counter_add", "gtn_counter_reset", "gtn_counter_release"} {
		if !found[symbol] {
			t.Fatalf("native stack evidence is missing C ABI symbol %s:\n%s", symbol, content)
		}
	}
}

func TestBuildDirRejectsLinkedStaticRAMOverProfile(t *testing.T) {
	if _, err := exec.LookPath("nim"); err != nil {
		t.Skip("Nim 2.2 is not installed")
	}
	profilePath := writeTargetProfile(t, strings.Replace(
		validTargetProfileJSON,
		`"maxStaticBytes": 524288`,
		`"maxStaticBytes": 262144`,
		1,
	))
	_, diagnostics := BuildDirWithOptions(
		context.Background(),
		filepath.Join("testdata", "p0_core"),
		t.TempDir(),
		BuildOptions{Backend: BackendC, TargetProfilePath: profilePath},
	)
	if len(diagnostics) == 0 || !strings.Contains(formatDiagnostics(diagnostics), "exceeding target memory.maxStaticBytes 262144") {
		t.Fatalf("BuildDirWithOptions diagnostics = %q", formatDiagnostics(diagnostics))
	}
}

func TestBuildDirLinksStrictFixedArenaAcrossProfilesAndBackends(t *testing.T) {
	if _, err := exec.LookPath("nim"); err != nil {
		t.Skip("Nim 2.2 is not installed")
	}
	profilePath := writeTargetProfile(t, validTargetProfileJSON)
	for _, test := range []struct {
		name    string
		fixture string
		backend Backend
	}{
		{"P0-C++", "p0_core", BackendCPP},
		{"P1-C", "p1_bytes", BackendC},
		{"P1-C++", "p1_bytes", BackendCPP},
	} {
		t.Run(test.name, func(t *testing.T) {
			artifacts, diagnostics := BuildDirWithOptions(
				context.Background(),
				filepath.Join("testdata", test.fixture),
				t.TempDir(),
				BuildOptions{Backend: test.backend, TargetProfilePath: profilePath},
			)
			if len(diagnostics) != 0 {
				t.Fatalf("BuildDirWithOptions diagnostics:\n%s", formatDiagnostics(diagnostics))
			}
			if _, err := os.Stat(artifacts.FixedArenaSource); err != nil {
				t.Fatalf("fixed arena source is missing: %v", err)
			}
			if output, err := exec.Command(artifacts.NativeBinary).CombinedOutput(); err != nil {
				t.Fatalf("strict native artifact failed: %v\n%s", err, output)
			}
		})
	}
}

func TestTargetProfileRejectsStaticallyOversizedContainers(t *testing.T) {
	profile := TargetProfile{
		Version: targetProfileVersion,
		Target:  "static-bound-test",
		Memory: TargetMemoryLimits{
			Allocator:         "fixed-arena",
			ArenaBytes:        64,
			MaxStaticBytes:    128,
			MaxStackBytes:     64,
			MaxObjects:        16,
			MaxSliceBytes:     4,
			MaxMapEntries:     1,
			MaxOwnershipDepth: 4,
		},
		Execution: TargetExecutionLimits{MaxLoopIterations: 10, MaxOperationBudget: 100},
	}
	for _, test := range []struct {
		fixture string
		reason  string
	}{
		{"p1_map", "map size hint 2 exceeds target maxMapEntries 1"},
		{"p1_bytes", "byte-slice capacity 5 exceeds target maxSliceBytes 4"},
	} {
		t.Run(test.fixture, func(t *testing.T) {
			_, diagnostics := compileDir(filepath.Join("testdata", test.fixture), &profile)
			if len(diagnostics) == 0 || !strings.Contains(formatDiagnostics(diagnostics), test.reason) {
				t.Fatalf("diagnostics = %q, want %q", formatDiagnostics(diagnostics), test.reason)
			}
		})
	}
}

func TestTargetProfileContainerBoundsDifferential(t *testing.T) {
	if _, err := exec.LookPath("nim"); err != nil {
		t.Skip("Nim 2.2 is not installed")
	}
	profile := TargetProfile{
		Version: targetProfileVersion,
		Target:  "bounded-differential",
		Memory: TargetMemoryLimits{
			Allocator:         "fixed-arena",
			ArenaBytes:        4096,
			MaxStaticBytes:    8192,
			MaxStackBytes:     1024,
			MaxObjects:        64,
			MaxSliceBytes:     5,
			MaxMapEntries:     2,
			MaxOwnershipDepth: 16,
		},
		Execution: TargetExecutionLimits{MaxLoopIterations: 1000, MaxOperationBudget: 10000},
	}
	for _, fixtureName := range []string{"p1_map", "p1_bytes", "p1_slice_full", "p1_slice_literal", "p1_slice_append", "p1_slice_append_spread", "p1_slice_append_string"} {
		t.Run(fixtureName, func(t *testing.T) {
			fixture := filepath.Join("testdata", fixtureName)
			goTest := exec.Command("go", "test", "./"+filepath.ToSlash(fixture))
			goTest.Env = append(os.Environ(), "GOCACHE="+filepath.Join(t.TempDir(), "go-cache"))
			if output, err := goTest.CombinedOutput(); err != nil {
				t.Fatalf("bounded Go baseline failed: %v\n%s", err, output)
			}
			result, diagnostics := compileDir(fixture, &profile)
			if len(diagnostics) != 0 {
				t.Fatalf("compileDir diagnostics:\n%s", formatDiagnostics(diagnostics))
			}
			temp := t.TempDir()
			nimPath := filepath.Join(temp, "bounded.nim")
			source := append([]byte(nil), result.NimSource...)
			source = append(source, []byte("\nwhen isMainModule:\n  echo g526573756c74()\n")...)
			if err := os.WriteFile(nimPath, source, 0o600); err != nil {
				t.Fatal(err)
			}
			binary := filepath.Join(temp, "bounded")
			build := exec.Command("nim", "c", "--mm:arc", "--hints:off", "--warnings:off",
				"-d:goTargetBoundedContainers", "-d:goTargetMaxSliceBytes=5", "-d:goTargetMaxMapEntries=2",
				"-d:goTargetMaxObjects=64", "-d:goTargetAllowAllocationAfterInit=true",
				"--nimcache:"+filepath.Join(temp, "nimcache"), "--out:"+binary, nimPath)
			if output, err := build.CombinedOutput(); err != nil {
				t.Fatalf("bounded generated Nim failed to compile: %v\n%s", err, output)
			}
			output, err := exec.Command(binary).CombinedOutput()
			if err != nil {
				t.Fatalf("bounded generated Nim failed: %v\n%s", err, output)
			}
			oracle, err := os.ReadFile(filepath.Join(fixture, "oracle.txt"))
			if err != nil {
				t.Fatal(err)
			}
			if strings.TrimSpace(string(output)) != strings.TrimSpace(string(oracle)) {
				t.Fatalf("bounded Nim result = %q, Go oracle = %q", output, oracle)
			}
		})
	}
}

func TestTargetProfileFreezesGeneratedAllocationsAfterInit(t *testing.T) {
	if _, err := exec.LookPath("nim"); err != nil {
		t.Skip("Nim 2.2 is not installed")
	}
	profile := TargetProfile{
		Version: targetProfileVersion,
		Target:  "allocation-freeze",
		Memory: TargetMemoryLimits{
			Allocator:                "fixed-arena",
			ArenaBytes:               4096,
			MaxStaticBytes:           8192,
			MaxStackBytes:            1024,
			MaxObjects:               8,
			MaxSliceBytes:            5,
			MaxMapEntries:            2,
			MaxOwnershipDepth:        4,
			AllowAllocationAfterInit: false,
		},
		Execution: TargetExecutionLimits{MaxLoopIterations: 1000, MaxOperationBudget: 10000},
	}
	result, diagnostics := compileDir(filepath.Join("testdata", "p1_bytes"), &profile)
	if len(diagnostics) != 0 {
		t.Fatalf("compileDir diagnostics:\n%s", formatDiagnostics(diagnostics))
	}
	temp := t.TempDir()
	nimPath := filepath.Join(temp, "frozen.nim")
	source := append([]byte(nil), result.NimSource...)
	source = append(source, []byte("\nwhen isMainModule:\n  try:\n    discard g526573756c74()\n    echo \"not-frozen\"\n  except ValueError:\n    echo \"frozen\"\n")...)
	if err := os.WriteFile(nimPath, source, 0o600); err != nil {
		t.Fatal(err)
	}
	binary := filepath.Join(temp, "frozen")
	build := exec.Command("nim", "c", "--mm:arc", "--hints:off", "--warnings:off",
		"-d:goTargetBoundedContainers", "-d:goTargetMaxSliceBytes=5", "-d:goTargetMaxMapEntries=2",
		"-d:goTargetMaxObjects=8", "-d:goTargetAllowAllocationAfterInit=false",
		"--nimcache:"+filepath.Join(temp, "nimcache"), "--out:"+binary, nimPath)
	if output, err := build.CombinedOutput(); err != nil {
		t.Fatalf("frozen generated Nim failed to compile: %v\n%s", err, output)
	}
	output, err := exec.Command(binary).CombinedOutput()
	if err != nil || strings.TrimSpace(string(output)) != "frozen" {
		t.Fatalf("frozen generated Nim = %v, output %q", err, output)
	}
}

func TestTargetProfileReportsCanonicalLocalWorkBounds(t *testing.T) {
	profile := targetWorkTestProfile()
	result, diagnostics := compileDir(filepath.Join("testdata", "p0_core"), &profile)
	if len(diagnostics) != 0 {
		t.Fatalf("compileDir diagnostics:\n%s", formatDiagnostics(diagnostics))
	}
	var report Report
	if err := json.Unmarshal(result.ProfileJSON, &report); err != nil {
		t.Fatal(err)
	}
	assertFunctionWorkBound(t, report.WorkBounds, "core.Result", 3, 63)

	result, diagnostics = compileDir(filepath.Join("testdata", "target_switch"), &profile)
	if len(diagnostics) != 0 {
		t.Fatalf("compileDir switch diagnostics:\n%s", formatDiagnostics(diagnostics))
	}
	if err := json.Unmarshal(result.ProfileJSON, &report); err != nil {
		t.Fatal(err)
	}
	assertFunctionWorkBound(t, report.WorkBounds, "targetswitch.Classify", 0, 7)

	profile.Memory.MaxSliceBytes = 5
	result, diagnostics = compileDir(filepath.Join("testdata", "p1_bytes"), &profile)
	if len(diagnostics) != 0 {
		t.Fatalf("compileDir P1 diagnostics:\n%s", formatDiagnostics(diagnostics))
	}
	if err := json.Unmarshal(result.ProfileJSON, &report); err != nil {
		t.Fatal(err)
	}
	assertFunctionWorkBound(t, report.WorkBounds, "bytesfixture.Fill", 5, 17)

	result, diagnostics = compileDir(filepath.Join("testdata", "target_nested_work"), &profile)
	if len(diagnostics) != 0 {
		t.Fatalf("compileDir nested-work diagnostics:\n%s", formatDiagnostics(diagnostics))
	}
	if err := json.Unmarshal(result.ProfileJSON, &report); err != nil {
		t.Fatal(err)
	}
	assertFunctionWorkBound(t, report.WorkBounds, "targetnestedwork.Result", 3, 30)

	result, diagnostics = compileDir(filepath.Join("testdata", "target_minmax"), &profile)
	if len(diagnostics) != 0 {
		t.Fatalf("compileDir min/max diagnostics:\n%s", formatDiagnostics(diagnostics))
	}
	if err := json.Unmarshal(result.ProfileJSON, &report); err != nil {
		t.Fatal(err)
	}
	assertFunctionWorkBound(t, report.WorkBounds, "targetminmax.Result", 0, 5)
	assertFunctionWorkBound(t, report.WorkBounds, "targetminmax.FloatResult", 0, 13)

	profile.Memory.MaxSliceBytes = 5
	result, diagnostics = compileDir(filepath.Join("testdata", "target_slice_clear"), &profile)
	if len(diagnostics) != 0 {
		t.Fatalf("compileDir slice-clear diagnostics:\n%s", formatDiagnostics(diagnostics))
	}
	if err := json.Unmarshal(result.ProfileJSON, &report); err != nil {
		t.Fatal(err)
	}
	assertFunctionWorkBound(t, report.WorkBounds, "targetsliceclear.Clear", 0, 6)

	result, diagnostics = compileDir(filepath.Join("testdata", "target_slice_range"), &profile)
	if len(diagnostics) != 0 {
		t.Fatalf("compileDir slice-range diagnostics:\n%s", formatDiagnostics(diagnostics))
	}
	if err := json.Unmarshal(result.ProfileJSON, &report); err != nil {
		t.Fatal(err)
	}
	assertFunctionWorkBound(t, report.WorkBounds, "targetslicerange.Sum", 5, 13)

	result, diagnostics = compileDir(filepath.Join("testdata", "target_slice_copy"), &profile)
	if len(diagnostics) != 0 {
		t.Fatalf("compileDir slice-copy diagnostics:\n%s", formatDiagnostics(diagnostics))
	}
	if err := json.Unmarshal(result.ProfileJSON, &report); err != nil {
		t.Fatal(err)
	}
	assertFunctionWorkBound(t, report.WorkBounds, "targetslicecopy.Copy", 0, 25)
	assertFunctionWorkBound(t, report.WorkBounds, "targetslicecopy.CopyString", 0, 25)

	result, diagnostics = compileDir(filepath.Join("testdata", "target_slice_append"), &profile)
	if len(diagnostics) != 0 {
		t.Fatalf("compileDir slice-append diagnostics:\n%s", formatDiagnostics(diagnostics))
	}
	if err := json.Unmarshal(result.ProfileJSON, &report); err != nil {
		t.Fatal(err)
	}
	assertFunctionWorkBound(t, report.WorkBounds, "targetsliceappend.AppendLength", 0, 90)

	result, diagnostics = compileDir(filepath.Join("testdata", "target_slice_append_spread"), &profile)
	if len(diagnostics) != 0 {
		t.Fatalf("compileDir slice-spread-append diagnostics:\n%s", formatDiagnostics(diagnostics))
	}
	if err := json.Unmarshal(result.ProfileJSON, &report); err != nil {
		t.Fatal(err)
	}
	assertFunctionWorkBound(t, report.WorkBounds, "targetsliceappendspread.AppendLength", 0, 111)

	result, diagnostics = compileDir(filepath.Join("testdata", "target_slice_append_string"), &profile)
	if len(diagnostics) != 0 {
		t.Fatalf("compileDir string-spread-append diagnostics:\n%s", formatDiagnostics(diagnostics))
	}
	if err := json.Unmarshal(result.ProfileJSON, &report); err != nil {
		t.Fatal(err)
	}
	assertFunctionWorkBound(t, report.WorkBounds, "targetsliceappendstring.AppendLength", 0, 111)

	result, diagnostics = compileDir(filepath.Join("testdata", "target_slice_literal"), &profile)
	if len(diagnostics) != 0 {
		t.Fatalf("compileDir slice-literal diagnostics:\n%s", formatDiagnostics(diagnostics))
	}
	if err := json.Unmarshal(result.ProfileJSON, &report); err != nil {
		t.Fatal(err)
	}
	assertFunctionWorkBound(t, report.WorkBounds, "targetsliceliteral.LiteralLength", 0, 73)

	result, diagnostics = compileDir(filepath.Join("testdata", "target_string_index"), &profile)
	if len(diagnostics) != 0 {
		t.Fatalf("compileDir string-index diagnostics:\n%s", formatDiagnostics(diagnostics))
	}
	if err := json.Unmarshal(result.ProfileJSON, &report); err != nil {
		t.Fatal(err)
	}
	assertFunctionWorkBound(t, report.WorkBounds, "targetstringindex.ByteAt", 0, 5)

	result, diagnostics = compileDir(filepath.Join("testdata", "target_string_len"), &profile)
	if len(diagnostics) != 0 {
		t.Fatalf("compileDir string-len diagnostics:\n%s", formatDiagnostics(diagnostics))
	}
	if err := json.Unmarshal(result.ProfileJSON, &report); err != nil {
		t.Fatal(err)
	}
	assertFunctionWorkBound(t, report.WorkBounds, "targetstringlen.ByteLength", 0, 2)

	result, diagnostics = compileDir(filepath.Join("testdata", "target_rune_literal"), &profile)
	if len(diagnostics) != 0 {
		t.Fatalf("compileDir rune-literal diagnostics:\n%s", formatDiagnostics(diagnostics))
	}
	if err := json.Unmarshal(result.ProfileJSON, &report); err != nil {
		t.Fatal(err)
	}
	assertFunctionWorkBound(t, report.WorkBounds, "targetruneliteral.Value", 0, 1)

	result, diagnostics = compileDir(filepath.Join("testdata", "target_iota"), &profile)
	if len(diagnostics) != 0 {
		t.Fatalf("compileDir iota diagnostics:\n%s", formatDiagnostics(diagnostics))
	}
	if err := json.Unmarshal(result.ProfileJSON, &report); err != nil {
		t.Fatal(err)
	}
	assertFunctionWorkBound(t, report.WorkBounds, "targetiota.Result", 0, 1)

	result, diagnostics = compileDir(filepath.Join("testdata", "target_integer_string_constant"), &profile)
	if len(diagnostics) != 0 {
		t.Fatalf("compileDir constant integer-string diagnostics:\n%s", formatDiagnostics(diagnostics))
	}
	if err := json.Unmarshal(result.ProfileJSON, &report); err != nil {
		t.Fatal(err)
	}
	assertFunctionWorkBound(t, report.WorkBounds, "targetintegerstringconstant.Constant", 0, 1)

	result, diagnostics = compileDir(filepath.Join("testdata", "target_constant_string_range"), &profile)
	if len(diagnostics) != 0 {
		t.Fatalf("compileDir constant-string-range diagnostics:\n%s", formatDiagnostics(diagnostics))
	}
	if err := json.Unmarshal(result.ProfileJSON, &report); err != nil {
		t.Fatal(err)
	}
	assertFunctionWorkBound(t, report.WorkBounds, "targetconstantstringrange.Constant", 3, 9)
}

func TestTargetProfileChargesMinMaxOperations(t *testing.T) {
	profile := targetWorkTestProfile()
	profile.Execution.MaxOperationBudget = 12
	_, diagnostics := compileDir(filepath.Join("testdata", "target_minmax"), &profile)
	want := "function targetminmax.FloatResult entry operation bound 13 exceeds target maxOperationBudget 12"
	if len(diagnostics) == 0 || !strings.Contains(formatDiagnostics(diagnostics), want) {
		t.Fatalf("strict diagnostics = %q, want %q", formatDiagnostics(diagnostics), want)
	}
}

func TestTargetProfileChargesLabeledStatementBody(t *testing.T) {
	profile := targetWorkTestProfile()
	result, diagnostics := compileDir(filepath.Join("testdata", "target_labeled_break"), &profile)
	if len(diagnostics) != 0 {
		t.Fatalf("compileDir labeled-break diagnostics:\n%s", formatDiagnostics(diagnostics))
	}
	var report Report
	if err := json.Unmarshal(result.ProfileJSON, &report); err != nil {
		t.Fatal(err)
	}
	assertFunctionWorkBound(t, report.WorkBounds, "targetlabeledbreak.Result", 3, 61)

	profile.Execution.MaxOperationBudget = 60
	_, diagnostics = compileDir(filepath.Join("testdata", "target_labeled_break"), &profile)
	want := "function targetlabeledbreak.Result entry operation bound 61 exceeds target maxOperationBudget 60"
	if len(diagnostics) == 0 || !strings.Contains(formatDiagnostics(diagnostics), want) {
		t.Fatalf("strict diagnostics = %q, want %q", formatDiagnostics(diagnostics), want)
	}

	profile = targetWorkTestProfile()
	result, diagnostics = compileDir(filepath.Join("testdata", "target_labeled_continue"), &profile)
	if len(diagnostics) != 0 {
		t.Fatalf("compileDir labeled-continue diagnostics:\n%s", formatDiagnostics(diagnostics))
	}
	if err := json.Unmarshal(result.ProfileJSON, &report); err != nil {
		t.Fatal(err)
	}
	assertFunctionWorkBound(t, report.WorkBounds, "targetlabeledcontinue.Result", 3, 61)

	profile.Execution.MaxOperationBudget = 60
	_, diagnostics = compileDir(filepath.Join("testdata", "target_labeled_continue"), &profile)
	want = "function targetlabeledcontinue.Result entry operation bound 61 exceeds target maxOperationBudget 60"
	if len(diagnostics) == 0 || !strings.Contains(formatDiagnostics(diagnostics), want) {
		t.Fatalf("strict diagnostics = %q, want %q", formatDiagnostics(diagnostics), want)
	}
}

func TestTargetProfileChargesByteSliceCopyOperations(t *testing.T) {
	profile := targetWorkTestProfile()
	profile.Memory.MaxSliceBytes = 5
	profile.Execution.MaxOperationBudget = 24
	_, diagnostics := compileDir(filepath.Join("testdata", "target_slice_copy"), &profile)
	want := "function targetslicecopy.Copy entry operation bound 25 exceeds target maxOperationBudget 24"
	if len(diagnostics) == 0 || !strings.Contains(formatDiagnostics(diagnostics), want) {
		t.Fatalf("strict diagnostics = %q, want %q", formatDiagnostics(diagnostics), want)
	}
}

func TestTargetProfileChargesByteSliceAppendOperations(t *testing.T) {
	profile := targetWorkTestProfile()
	profile.Memory.MaxSliceBytes = 5
	profile.Execution.MaxOperationBudget = 89
	_, diagnostics := compileDir(filepath.Join("testdata", "target_slice_append"), &profile)
	want := "function targetsliceappend.AppendLength entry operation bound 90 exceeds target maxOperationBudget 89"
	if len(diagnostics) == 0 || !strings.Contains(formatDiagnostics(diagnostics), want) {
		t.Fatalf("strict diagnostics = %q, want %q", formatDiagnostics(diagnostics), want)
	}
}

func TestTargetProfileChargesByteSliceSpreadAppendOperations(t *testing.T) {
	profile := targetWorkTestProfile()
	profile.Memory.MaxSliceBytes = 5
	profile.Execution.MaxOperationBudget = 110
	_, diagnostics := compileDir(filepath.Join("testdata", "target_slice_append_spread"), &profile)
	want := "function targetsliceappendspread.AppendLength entry operation bound 111 exceeds target maxOperationBudget 110"
	if len(diagnostics) == 0 || !strings.Contains(formatDiagnostics(diagnostics), want) {
		t.Fatalf("strict diagnostics = %q, want %q", formatDiagnostics(diagnostics), want)
	}
}

func TestTargetProfileChargesByteSliceStringAppendOperations(t *testing.T) {
	profile := targetWorkTestProfile()
	profile.Memory.MaxSliceBytes = 5
	profile.Execution.MaxOperationBudget = 110
	_, diagnostics := compileDir(filepath.Join("testdata", "target_slice_append_string"), &profile)
	want := "function targetsliceappendstring.AppendLength entry operation bound 111 exceeds target maxOperationBudget 110"
	if len(diagnostics) == 0 || !strings.Contains(formatDiagnostics(diagnostics), want) {
		t.Fatalf("strict diagnostics = %q, want %q", formatDiagnostics(diagnostics), want)
	}
}

func TestTargetProfileChargesByteSliceLiteralOperations(t *testing.T) {
	profile := targetWorkTestProfile()
	profile.Memory.MaxSliceBytes = 5
	profile.Execution.MaxOperationBudget = 72
	_, diagnostics := compileDir(filepath.Join("testdata", "target_slice_literal"), &profile)
	want := "function targetsliceliteral.LiteralLength entry operation bound 73 exceeds target maxOperationBudget 72"
	if len(diagnostics) == 0 || !strings.Contains(formatDiagnostics(diagnostics), want) {
		t.Fatalf("strict diagnostics = %q, want %q", formatDiagnostics(diagnostics), want)
	}
}

func TestTargetProfileChargesStringIndexOperations(t *testing.T) {
	profile := targetWorkTestProfile()
	profile.Execution.MaxOperationBudget = 4
	_, diagnostics := compileDir(filepath.Join("testdata", "target_string_index"), &profile)
	want := "function targetstringindex.ByteAt entry operation bound 5 exceeds target maxOperationBudget 4"
	if len(diagnostics) == 0 || !strings.Contains(formatDiagnostics(diagnostics), want) {
		t.Fatalf("strict diagnostics = %q, want %q", formatDiagnostics(diagnostics), want)
	}
}

func TestTargetProfileChargesStringLengthOperations(t *testing.T) {
	profile := targetWorkTestProfile()
	profile.Execution.MaxOperationBudget = 1
	_, diagnostics := compileDir(filepath.Join("testdata", "target_string_len"), &profile)
	want := "function targetstringlen.ByteLength entry operation bound 2 exceeds target maxOperationBudget 1"
	if len(diagnostics) == 0 || !strings.Contains(formatDiagnostics(diagnostics), want) {
		t.Fatalf("strict diagnostics = %q, want %q", formatDiagnostics(diagnostics), want)
	}
}

func TestTargetProfileChargesRuneLiteralOperations(t *testing.T) {
	profile := targetWorkTestProfile()
	profile.Execution.MaxOperationBudget = 0
	_, diagnostics := compileDir(filepath.Join("testdata", "target_rune_literal"), &profile)
	want := "function targetruneliteral.Value entry operation bound 1 exceeds target maxOperationBudget 0"
	if len(diagnostics) == 0 || !strings.Contains(formatDiagnostics(diagnostics), want) {
		t.Fatalf("strict diagnostics = %q, want %q", formatDiagnostics(diagnostics), want)
	}
}

func TestTargetProfileRejectsDynamicIntegerToString(t *testing.T) {
	profile := targetWorkTestProfile()
	_, diagnostics := compileDir(filepath.Join("testdata", "target_reject_integer_string_dynamic"), &profile)
	want := "strict target dynamic integer-to-string conversion requires fixed-arena string storage"
	if len(diagnostics) == 0 || !strings.Contains(formatDiagnostics(diagnostics), want) {
		t.Fatalf("strict diagnostics = %q, want %q", formatDiagnostics(diagnostics), want)
	}
}

func TestTargetProfileRejectsByteSliceToString(t *testing.T) {
	profile := targetWorkTestProfile()
	_, diagnostics := compileDir(filepath.Join("testdata", "target_reject_byte_slice_string"), &profile)
	want := "strict target byte-slice-to-string conversion requires fixed-arena string storage"
	if len(diagnostics) == 0 || !strings.Contains(formatDiagnostics(diagnostics), want) {
		t.Fatalf("strict diagnostics = %q, want %q", formatDiagnostics(diagnostics), want)
	}
}

func TestTargetProfileRejectsRuneSliceToString(t *testing.T) {
	profile := targetWorkTestProfile()
	_, diagnostics := compileDir(filepath.Join("testdata", "target_reject_rune_slice_string"), &profile)
	want := "strict target rune-slice-to-string conversion requires bounded rune storage and fixed-arena strings"
	if len(diagnostics) == 0 || !strings.Contains(formatDiagnostics(diagnostics), want) {
		t.Fatalf("strict diagnostics = %q, want %q", formatDiagnostics(diagnostics), want)
	}
}

func TestTargetProfileRejectsOversizedByteSliceLiteral(t *testing.T) {
	profile := targetWorkTestProfile()
	profile.Memory.MaxSliceBytes = 5
	_, diagnostics := compileDir(filepath.Join("testdata", "target_slice_literal_oversize"), &profile)
	want := "byte-slice literal length 6 exceeds target maxSliceBytes 5"
	if len(diagnostics) == 0 || !strings.Contains(formatDiagnostics(diagnostics), want) {
		t.Fatalf("strict diagnostics = %q, want %q", formatDiagnostics(diagnostics), want)
	}
}

func TestTargetProfileReportsInterproceduralAndContainerWorkBounds(t *testing.T) {
	profile := targetWorkTestProfile()
	result, diagnostics := compileDir(filepath.Join("testdata", "target_interprocedural_work"), &profile)
	if len(diagnostics) != 0 {
		t.Fatalf("compileDir diagnostics:\n%s", formatDiagnostics(diagnostics))
	}
	var report Report
	if err := json.Unmarshal(result.ProfileJSON, &report); err != nil {
		t.Fatal(err)
	}
	assertFunctionEntryWorkBound(t, report.WorkBounds, "targetinterproceduralwork.Leaf", 13, 13)
	assertFunctionEntryWorkBound(t, report.WorkBounds, "targetinterproceduralwork.Middle", 1, 27)
	assertFunctionEntryWorkBound(t, report.WorkBounds, "targetinterproceduralwork.Result", 1, 28)

	result, diagnostics = compileDir(filepath.Join("testdata", "p0_import"), &profile)
	if len(diagnostics) != 0 {
		t.Fatalf("compileDir import diagnostics:\n%s", formatDiagnostics(diagnostics))
	}
	if err := json.Unmarshal(result.ProfileJSON, &report); err != nil {
		t.Fatal(err)
	}
	assertFunctionEntryWorkBound(t, report.WorkBounds, "imported.Result", 4, 12)

	result, diagnostics = compileDir(filepath.Join("testdata", "p1_map"), &profile)
	if len(diagnostics) != 0 {
		t.Fatalf("compileDir map diagnostics:\n%s", formatDiagnostics(diagnostics))
	}
	if err := json.Unmarshal(result.ProfileJSON, &report); err != nil {
		t.Fatal(err)
	}
	assertFunctionEntryWorkBound(t, report.WorkBounds, "mapfixture.NewValues", 79, 79)
	assertFunctionEntryWorkBound(t, report.WorkBounds, "mapfixture.Delete", 5, 5)
	assertFunctionEntryWorkBound(t, report.WorkBounds, "mapfixture.Result", 146, 746)
	assertFunctionEntryWorkBound(t, report.WorkBounds, "mapfixture.RangeAssign", 13, 13)

	result, diagnostics = compileDir(filepath.Join("testdata", "p1_named_collections"), &profile)
	if len(diagnostics) != 0 {
		t.Fatalf("compileDir named-collection diagnostics:\n%s", formatDiagnostics(diagnostics))
	}
	if err := json.Unmarshal(result.ProfileJSON, &report); err != nil {
		t.Fatal(err)
	}
	assertFunctionEntryWorkBound(t, report.WorkBounds, "namedcollections.ClearBytes", 17, 17)
	assertFunctionEntryWorkBound(t, report.WorkBounds, "namedcollections.ClearScores", 5, 5)

	result, diagnostics = compileDir(filepath.Join("testdata", "p1_array_conversion"), &profile)
	if len(diagnostics) != 0 {
		t.Fatalf("compileDir array-conversion diagnostics:\n%s", formatDiagnostics(diagnostics))
	}
	if err := json.Unmarshal(result.ProfileJSON, &report); err != nil {
		t.Fatal(err)
	}
	assertFunctionEntryWorkBound(t, report.WorkBounds, "arrayconversion.CopyTwo", 10, 10)
	assertFunctionEntryWorkBound(t, report.WorkBounds, "arrayconversion.CopyNamed", 10, 10)
	assertFunctionEntryWorkBound(t, report.WorkBounds, "arrayconversion.ViewTwo", 2, 2)
	assertFunctionEntryWorkBound(t, report.WorkBounds, "arrayconversion.ViewNamed", 2, 2)
	assertFunctionEntryWorkBound(t, report.WorkBounds, "arrayconversion.Zero", 2, 2)
	assertFunctionEntryWorkBound(t, report.WorkBounds, "arrayconversion.ZeroView", 2, 2)
	assertFunctionEntryWorkBound(t, report.WorkBounds, "arrayconversion.ShortCopy", 14, 14)
	assertFunctionEntryWorkBound(t, report.WorkBounds, "arrayconversion.ShortView", 2, 2)

	result, diagnostics = compileDir(filepath.Join("testdata", "p0_array_range"), &profile)
	if len(diagnostics) != 0 {
		t.Fatalf("compileDir fixed-array range diagnostics:\n%s", formatDiagnostics(diagnostics))
	}
	if err := json.Unmarshal(result.ProfileJSON, &report); err != nil {
		t.Fatal(err)
	}
	assertFunctionWorkBound(t, report.WorkBounds, "arrayrange.ValueSnapshot", 3, 13)
	assertFunctionWorkBound(t, report.WorkBounds, "arrayrange.ArrayEvaluatedOnce", 3, 10)
	assertFunctionWorkBound(t, report.WorkBounds, "arrayrange.ContinueBreak", 5, 34)
	assertFunctionWorkBound(t, report.WorkBounds, "arrayrange.NoVariables", 2, 7)
	assertFunctionWorkBound(t, report.WorkBounds, "arrayrange.ZeroLength", 0, 2)
	assertFunctionWorkBound(t, report.WorkBounds, "arrayrange.NamedArray", 3, 10)
	assertFunctionWorkBound(t, report.WorkBounds, "arrayrange.StringSnapshot", 2, 16)

	result, diagnostics = compileDir(filepath.Join("testdata", "p1_array_range"), &profile)
	if len(diagnostics) != 0 {
		t.Fatalf("compileDir pointer-array range diagnostics:\n%s", formatDiagnostics(diagnostics))
	}
	if err := json.Unmarshal(result.ProfileJSON, &report); err != nil {
		t.Fatal(err)
	}
	assertFunctionWorkBound(t, report.WorkBounds, "pointerarrayrange.PointerLive", 3, 97)
	assertFunctionWorkBound(t, report.WorkBounds, "pointerarrayrange.ZeroPointer", 0, 6)
}

func TestTargetProfileRejectsExpandedCallWork(t *testing.T) {
	profile := targetWorkTestProfile()
	profile.Execution.MaxOperationBudget = 20
	_, diagnostics := compileDir(filepath.Join("testdata", "target_interprocedural_work"), &profile)
	want := "function targetinterproceduralwork.Middle entry operation bound 27 exceeds target maxOperationBudget 20"
	if len(diagnostics) == 0 || !strings.Contains(formatDiagnostics(diagnostics), want) {
		t.Fatalf("strict diagnostics = %q, want %q", formatDiagnostics(diagnostics), want)
	}
}

func TestTargetProfileChargesOwnershipAndABIAdapters(t *testing.T) {
	profile := targetWorkTestProfile()
	result, diagnostics := compileDir(filepath.Join("testdata", "p1_handle"), &profile)
	if len(diagnostics) != 0 {
		t.Fatalf("compileDir diagnostics:\n%s", formatDiagnostics(diagnostics))
	}
	var report Report
	if err := json.Unmarshal(result.ProfileJSON, &report); err != nil {
		t.Fatal(err)
	}
	assertFunctionEntryWorkBound(t, report.WorkBounds, "handlefixture.NewCounter", 67, 67)
	assertABIWorkBound(t, report.ABIWorkBounds, "gtn_new_counter", "constructor", 82)
	assertABIWorkBound(t, report.ABIWorkBounds, "gtn_counter_add", "method", 15)
	assertABIWorkBound(t, report.ABIWorkBounds, "gtn_counter_reset", "method", 13)
	assertABIWorkBound(t, report.ABIWorkBounds, "gtn_counter_release", "handle-release", 78)

	profile.Execution.MaxOperationBudget = 80
	_, diagnostics = compileDir(filepath.Join("testdata", "p1_handle"), &profile)
	want := "function handlefixture.Result entry operation bound 163 exceeds target maxOperationBudget 80"
	if len(diagnostics) == 0 || !strings.Contains(formatDiagnostics(diagnostics), want) {
		t.Fatalf("strict diagnostics = %q, want %q", formatDiagnostics(diagnostics), want)
	}

	profile = targetWorkTestProfile()
	profile.Execution.MaxOperationBudget = 600
	_, diagnostics = compileDir(filepath.Join("testdata", "p1_map"), &profile)
	want = "function mapfixture.Result entry operation bound 746 exceeds target maxOperationBudget 600"
	if len(diagnostics) == 0 || !strings.Contains(formatDiagnostics(diagnostics), want) {
		t.Fatalf("strict diagnostics = %q, want %q", formatDiagnostics(diagnostics), want)
	}
}

func TestTargetProfileEnforcesOwnedDestructionDepth(t *testing.T) {
	fixture := filepath.Join("..", "ownership", "testdata", "tree")
	profile := targetWorkTestProfile()
	result, diagnostics := compileDir(fixture, &profile)
	if len(diagnostics) != 0 {
		t.Fatalf("compileDir diagnostics:\n%s", formatDiagnostics(diagnostics))
	}
	var report Report
	if err := json.Unmarshal(result.ProfileJSON, &report); err != nil {
		t.Fatal(err)
	}
	if report.OwnershipDepth != 3 {
		t.Fatalf("maxOwnershipDepth = %d, want 3", report.OwnershipDepth)
	}
	assertFunctionEntryWorkBound(t, report.WorkBounds, "tree.NewDocument", 77, 77)
	assertFunctionEntryWorkBound(t, report.WorkBounds, "tree.Attach", 73, 73)
	assertFunctionEntryWorkBound(t, report.WorkBounds, "tree.OwnerOf", 6, 6)

	profile.Memory.MaxOwnershipDepth = 2
	_, diagnostics = compileDir(fixture, &profile)
	want := "owned destruction depth 3 exceeds target memory.maxOwnershipDepth 2"
	if len(diagnostics) == 0 || !strings.Contains(formatDiagnostics(diagnostics), want) {
		t.Fatalf("strict diagnostics = %q, want %q", formatDiagnostics(diagnostics), want)
	}
}

func TestTargetProfileRejectsUnboundedWorkAndRecursion(t *testing.T) {
	tests := []struct {
		fixture string
		profile TargetProfile
		reason  string
	}{
		{"target_unbounded_loop", targetWorkTestProfile(), "strict target for-loop requires a canonical statically bounded induction variable"},
		{"target_loop_limit", targetWorkTestProfile(), "loop bound 11 exceeds target maxLoopIterations 10"},
		{"target_array_range_limit", targetWorkTestProfile(), "loop bound 11 exceeds target maxLoopIterations 10"},
		{"target_operation_limit", targetWorkTestProfile(), "entry operation bound 20 exceeds target maxOperationBudget 10"},
		{"target_recursion", targetWorkTestProfile(), "strict target recursion is not supported without an explicit verified depth bound"},
		{"target_wrapping_loop", targetWorkTestProfile(), "strict target for-loop requires a canonical statically bounded induction variable"},
		{"target_foreign_uncontracted", targetWorkTestProfile(), "has no translated body or verified operation contract"},
		{"target_function_literal", targetWorkTestProfile(), "local function literals require a statically expanded operation bound"},
		{"target_string_minmax", targetWorkTestProfile(), "strict target min over strings requires a configured string comparison bound"},
		{"target_string_range", targetWorkTestProfile(), "strict target string range requires a constant string until a maximum UTF-8 byte length is configured"},
		{"target_string_slice", targetWorkTestProfile(), "strict target string slicing requires a configured maximum byte length"},
	}
	tests[3].profile.Execution.MaxLoopIterations = 4
	tests[3].profile.Execution.MaxOperationBudget = 10
	for _, test := range tests {
		t.Run(test.fixture, func(t *testing.T) {
			fixture := filepath.Join("testdata", test.fixture)
			if _, diagnostics := CompileDir(fixture); len(diagnostics) != 0 {
				t.Fatalf("hosted profile unexpectedly rejected fixture:\n%s", formatDiagnostics(diagnostics))
			}
			_, diagnostics := compileDir(fixture, &test.profile)
			if len(diagnostics) == 0 || !strings.Contains(formatDiagnostics(diagnostics), test.reason) {
				t.Fatalf("strict diagnostics = %q, want %q", formatDiagnostics(diagnostics), test.reason)
			}
		})
	}
}

func targetWorkTestProfile() TargetProfile {
	return TargetProfile{
		Version: targetProfileVersion,
		Target:  "work-test",
		Memory: TargetMemoryLimits{
			Allocator:                "fixed-arena",
			ArenaBytes:               4096,
			MaxStaticBytes:           8192,
			MaxStackBytes:            1024,
			MaxObjects:               64,
			MaxSliceBytes:            16,
			MaxMapEntries:            4,
			MaxOwnershipDepth:        16,
			AllowAllocationAfterInit: true,
		},
		Execution: TargetExecutionLimits{MaxLoopIterations: 10, MaxOperationBudget: 1000},
	}
}

func assertFunctionWorkBound(t *testing.T, bounds []FunctionWorkBound, name string, iterations, operations uint64) {
	t.Helper()
	for _, bound := range bounds {
		if bound.Function != name {
			continue
		}
		if bound.MaxSingleLoopIterations != iterations || bound.LocalOperationBound != operations {
			t.Fatalf("work bound for %s = %+v, want iterations %d and operations %d", name, bound, iterations, operations)
		}
		return
	}
	t.Fatalf("work bound for %s is missing: %+v", name, bounds)
}

func assertFunctionEntryWorkBound(t *testing.T, bounds []FunctionWorkBound, name string, local, entry uint64) {
	t.Helper()
	for _, bound := range bounds {
		if bound.Function != name {
			continue
		}
		if bound.LocalOperationBound != local || bound.EntryOperationBound != entry {
			t.Fatalf("work bound for %s = %+v, want local %d and entry %d", name, bound, local, entry)
		}
		return
	}
	t.Fatalf("work bound for %s is missing: %+v", name, bounds)
}

func assertABIWorkBound(t *testing.T, bounds []ABIWorkBound, symbol, kind string, operations uint64) {
	t.Helper()
	for _, bound := range bounds {
		if bound.Symbol != symbol {
			continue
		}
		if bound.Kind != kind || bound.EntryOperationBound != operations {
			t.Fatalf("ABI work bound for %s = %+v, want kind %s and operations %d", symbol, bound, kind, operations)
		}
		return
	}
	t.Fatalf("ABI work bound for %s is missing: %+v", symbol, bounds)
}

func writeTargetProfile(t *testing.T, content string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "target-profile.json")
	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
	return path
}

func targetProfileV3JSON(runtimeJSON string) string {
	return targetProfileWithRuntimeJSON(
		strings.Replace(validTargetProfileJSON, `"version": 2`, `"version": 3`, 1),
		runtimeJSON,
	)
}

func targetProfileWithRuntimeJSON(profileJSON, runtimeJSON string) string {
	return strings.Replace(
		profileJSON,
		`  "target": "baremetal-test",`,
		`  "target": "baremetal-test",`+"\n"+`  "runtime": `+runtimeJSON+`,`,
		1,
	)
}
