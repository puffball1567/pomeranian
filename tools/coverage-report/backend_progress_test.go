package main

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestBackendCatalogVersionedDenominators(t *testing.T) {
	if backendCatalogVersion != 2 {
		t.Fatal("new catalog version needs an explicit denominator/goal migration record")
	}
	for _, tc := range []struct {
		target                                 string
		total, supported, partial, unsupported int
		digest                                 string
	}{
		{"go", 44, 2, 22, 20, "6a7a7dc24d3bf03cfe176ca6587e5e75342c73b83dceea945301b2aef04b61c2"},
		{"cpp", 48, 2, 38, 8, "350b0cc67b80c9808ba071436649e477fd888cd83a90e6f6bad52cce2e157bf1"},
	} {
		t.Run(tc.target, func(t *testing.T) {
			rows := backendCatalog(tc.target)
			var goals strings.Builder
			for _, row := range rows {
				fmt.Fprintf(&goals, "%s\t%s\n", row.ID, row.Goal)
			}
			digest := fmt.Sprintf("%x", sha256.Sum256([]byte(goals.String())))
			if digest != tc.digest {
				t.Errorf("goal IDs/definitions changed: %s; review and version the denominator, not just this hash", digest)
			}
			if tc.target == "cpp" {
				historical := strings.Replace(goals.String(), "koichiro-verified safety contracts", "kenbi-verified safety contracts", 1)
				if prior := fmt.Sprintf("%x", sha256.Sum256([]byte(historical))); prior != "216432947a61e79113f45859ce4f492563902b00025aa513b94c339f38bd7199" {
					t.Fatalf("checker rename altered the version 1 goal inventory: %s", prior)
				}
			}
			r := summarizeBackend(tc.target, rows)
			if r.CommonTotal != 40 || r.Total != tc.total || r.Supported != tc.supported || r.Partial != tc.partial || r.Unsupported != tc.unsupported {
				t.Fatalf("unexpected catalog counts: total=%d supported=%d partial=%d unsupported=%d", r.Total, r.Supported, r.Partial, r.Unsupported)
			}
			if r.Supported+r.Partial+r.Unsupported != r.Total || r.SupportedPercent != percent(tc.supported, tc.total) || r.ReachPercent != percent(tc.supported+tc.partial, tc.total) {
				t.Fatal("progress arithmetic is inconsistent")
			}
		})
	}
	goRows, cppRows := backendCatalog("go"), backendCatalog("cpp")
	for i := 0; i < 40; i++ {
		if goRows[i].ID != cppRows[i].ID || goRows[i].Goal != cppRows[i].Goal {
			t.Fatalf("shared goal %d differs by target", i)
		}
	}
	if len(backendCatalog("unknown")) != 0 {
		t.Fatal("unknown backend received compatibility credit")
	}
}

func TestBackendCatalogEvidence(t *testing.T) {
	root, err := moduleRoot()
	if err != nil {
		t.Fatal(err)
	}
	if _, err := collectBackendProgress(root); err != nil {
		t.Fatal(err)
	}
}

func TestBackendCatalogRejectsUnsubstantiatedRecords(t *testing.T) {
	root, err := moduleRoot()
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		name   string
		mutate func([]backendCapability) []backendCapability
	}{
		{"duplicate", func(r []backendCapability) []backendCapability { return append(r, r[0]) }},
		{"unknown backend status", func(r []backendCapability) []backendCapability { r[0].Status = "almost"; return r }},
		{"unknown source status", func(r []backendCapability) []backendCapability { r[0].SourceStatus = "almost"; return r }},
		{"missing goal", func(r []backendCapability) []backendCapability { r[0].Goal = " "; return r }},
		{"missing scope", func(r []backendCapability) []backendCapability { r[0].Scope = ""; return r }},
		{"missing remaining work", func(r []backendCapability) []backendCapability { r[2].Remaining = ""; return r }},
		{"blank remaining work", func(r []backendCapability) []backendCapability { r[2].Remaining = " \n"; return r }},
		{"completed with gaps", func(r []backendCapability) []backendCapability { r[0].Remaining = "not finished"; return r }},
		{"source ahead of backend", func(r []backendCapability) []backendCapability { r[2].SourceStatus = syntaxSupported; return r }},
		{"source ahead of partial", func(r []backendCapability) []backendCapability { r[12].SourceStatus = syntaxSupported; return r }},
		{"no tests", func(r []backendCapability) []backendCapability { r[0].Evidence = nil; return r }},
		{"no implementation", func(r []backendCapability) []backendCapability { r[0].Implementation = nil; return r }},
		{"missing implementation", func(r []backendCapability) []backendCapability {
			r[0].Implementation = []string{"kir/absent.go"}
			return r
		}},
		{"absolute path", func(r []backendCapability) []backendCapability {
			r[0].Implementation = []string{filepath.Join(root, "kir/emit.go")}
			return r
		}},
		{"escaping path", func(r []backendCapability) []backendCapability {
			r[0].Implementation = []string{"../kir/emit.go"}
			return r
		}},
		{"directory", func(r []backendCapability) []backendCapability { r[0].Implementation = []string{"kir"}; return r }},
		{"missing test file", func(r []backendCapability) []backendCapability {
			r[0].Evidence = []backendEvidence{{"kir/absent_test.go", "TestAbsent"}}
			return r
		}},
		{"missing test declaration", func(r []backendCapability) []backendCapability {
			r[0].Evidence = []backendEvidence{kirEvidence("TestAbsent")}
			return r
		}},
		{"non-test symbol", func(r []backendCapability) []backendCapability {
			r[0].Evidence = []backendEvidence{kirEvidence("runGeneratedCPP")}
			return r
		}},
		{"non-test file", func(r []backendCapability) []backendCapability {
			r[0].Evidence = []backendEvidence{{"kir/emit.go", "TestAbsent"}}
			return r
		}},
		{"no source evidence", func(r []backendCapability) []backendCapability {
			r[0].Evidence = []backendEvidence{kirEvidence("TestGeneratedMatchesHandwritten")}
			return r
		}},
		{"partial silently promoted", func(r []backendCapability) []backendCapability { r[12].Status = syntaxSupported; return r }},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if err := validateBackendCatalog(root, tc.mutate(backendCatalog("go"))); err == nil {
				t.Fatal("invalid progress record accepted")
			}
		})
	}
}

func TestBackendCatalogDoesNotConfusePaths(t *testing.T) {
	lookup := func(target, id string) backendCapability {
		for _, row := range backendCatalog(target) {
			if row.ID == id {
				return row
			}
		}
		t.Fatalf("missing %s/%s", target, id)
		return backendCapability{}
	}
	for _, target := range []string{"go", "cpp"} {
		for _, id := range []string{"slices", "maps", "strings"} {
			if target == "cpp" && (id == "slices" || id == "maps") {
				row := lookup(target, id)
				if row.Status != syntaxPartial || row.SourceStatus != syntaxUnsupported {
					t.Fatal("owned C++ collections must not claim retained bridge support")
				}
				for _, evidence := range row.Evidence {
					if !strings.HasPrefix(evidence.Path, "kir/") && !strings.HasPrefix(evidence.Path, "internal/cppfrontendtest/") {
						t.Fatal("legacy evidence leaked into owned C++ collections")
					}
				}
				continue
			}
			if lookup(target, id).Status != syntaxUnsupported {
				t.Fatalf("legacy Go-to-Nim support leaked into %s/%s", target, id)
			}
		}
		if row := lookup(target, "arrays"); row.Status != syntaxPartial || row.SourceStatus != syntaxPartial {
			t.Fatalf("fixed scalar arrays must retain partial source/backend scope: %s", target)
		}
		if row := lookup(target, "portable-generics"); row.Status != syntaxPartial || row.SourceStatus != syntaxPartial {
			t.Fatalf("concrete source specialization must retain partial source/backend scope: %s", target)
		}
		if row := lookup(target, "source-module-imports"); row.Status != syntaxPartial || row.SourceStatus != syntaxPartial {
			t.Fatalf("relative source module linkage must retain partial scope: %s", target)
		}
		for _, id := range []string{"automatic-ownership", "borrowing-aliases"} {
			if lookup(target, id).SourceStatus != syntaxUnsupported {
				t.Fatalf("backend-only feature claimed as source support: %s/%s", target, id)
			}
		}
	}
	if lookup("cpp", "cpp-foreign-functions").Status != syntaxPartial || lookup("cpp", "cpp-foreign-functions").SourceStatus != syntaxUnsupported || lookup("go", "go-foreign-c-abi").Status != syntaxUnsupported {
		t.Fatal("native C++ calls confused with source imports or Go C ABI integration")
	}
	if lookup("go", "c-abi-exports").Status != syntaxUnsupported || lookup("cpp", "c-abi-exports").Status != syntaxPartial {
		t.Fatal("C++ extern C export confused with generated Go C ABI support")
	}
}

func TestProgressFormatsAndDocument(t *testing.T) {
	root, err := moduleRoot()
	if err != nil {
		t.Fatal(err)
	}
	p, err := collectBackendProgress(root)
	if err != nil {
		t.Fatal(err)
	}
	syntax := collectSyntaxProgress()
	data, err := formatProgress("json", syntax, p)
	if err != nil {
		t.Fatal(err)
	}
	var decoded struct {
		GoSyntaxProgress syntaxProgress  `json:"goSyntaxProgress"`
		BackendProgress  backendProgress `json:"backendProgress"`
	}
	if err := json.Unmarshal(data, &decoded); err != nil {
		t.Fatal(err)
	}
	if decoded.GoSyntaxProgress.Total != 87 || len(decoded.BackendProgress.Targets) != 2 || decoded.BackendProgress.CatalogVersion != backendCatalogVersion {
		t.Fatal("progress JSON lost separate denominators")
	}
	for _, claim := range []string{`"fixtures"`, `"aggregate"`, `"differentialEqualityRun"`, `"registryVerified"`, `"goVersion"`} {
		if bytes.Contains(data, []byte(claim)) {
			t.Fatalf("unmeasured evidence claim in fast report: %s", claim)
		}
	}
	markdown, err := formatProgress("markdown", syntax, p)
	if err != nil {
		t.Fatal(err)
	}
	doc, err := os.ReadFile(filepath.Join(root, "docs/backend-progress.md"))
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(bytes.TrimSpace(doc), bytes.TrimSpace(markdown)) {
		t.Fatal("docs/backend-progress.md is stale: regenerate from coverage-report -progress-only")
	}
	for _, target := range p.Targets {
		for _, row := range target.Capabilities {
			if !bytes.Contains(markdown, []byte("`"+row.ID+"`")) {
				t.Fatalf("missing checklist row %s", row.ID)
			}
		}
	}
	if _, err := formatProgress("unknown", syntax, p); err == nil {
		t.Fatal("unknown format accepted")
	}
	if got := markdownCell("a|b\nc\rd"); got != "a\\|b c d" {
		t.Fatalf("unsafe table cell %q", got)
	}
}

func TestProgressOnlyCLI(t *testing.T) {
	root, err := moduleRoot()
	if err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	binary := filepath.Join(dir, "coverage-report")
	ctx, cancel := context.WithTimeout(context.Background(), time.Minute)
	defer cancel()
	build := exec.CommandContext(ctx, "go", "build", "-buildvcs=false", "-o", binary, "./tools/coverage-report")
	build.Dir = root
	if out, err := build.CombinedOutput(); err != nil {
		t.Fatalf("build: %v\n%s", err, out)
	}
	// No executable search path: a fast report must not launch go test, a
	// compiler, sanitizer, or any other workload. This is not a pass claim
	// for the tests referenced by the emitted catalog.
	for _, tc := range []struct {
		args    []string
		success bool
	}{
		{[]string{"-progress-only", "-format=json"}, true},
		{[]string{"-progress-only"}, true},
		{[]string{"-progress-only", "-format=unknown"}, false},
		{[]string{"-progress-only", "-implementation-profile=unused"}, false},
		{[]string{"-progress-only", "-upstream-root=unused"}, false},
		{[]string{"-progress-only", "-onsentamago-root=unused"}, false},
	} {
		cmd := exec.CommandContext(ctx, binary, tc.args...)
		cmd.Dir = root
		cmd.Env = append(os.Environ(), "PATH="+dir, "TMPDIR="+dir)
		out, err := cmd.CombinedOutput()
		if (err == nil) != tc.success {
			t.Fatalf("%v: %v\n%s", tc.args, err, out)
		}
		if tc.success && !bytes.Contains(out, []byte("44")) {
			t.Fatal("CLI omitted planned denominator")
		}
	}
	files, err := os.ReadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	if len(files) != 1 || files[0].Name() != "coverage-report" {
		t.Fatalf("fast report left temporary artifacts: %v", files)
	}
}
