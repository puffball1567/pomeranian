package ownership

import (
	"go/ast"
	"go/parser"
	"go/token"
	"go/types"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestTreeOwnershipManifest(t *testing.T) {
	fset, pkg := checkFixture(t, "tree")
	manifest, err := LoadManifest(filepath.Join("testdata", "tree", "ownership.json"))
	if err != nil {
		t.Fatal(err)
	}
	report, diagnostics := Validate(fset, pkg, manifest)
	if len(diagnostics) != 0 {
		t.Fatalf("Validate diagnostics:\n%s", diagnosticText(diagnostics))
	}
	if len(report.Edges) != 4 {
		t.Fatalf("edge count = %d, want 4", len(report.Edges))
	}
	if report.MaxOwnedDepth != 3 {
		t.Fatalf("max owned depth = %d, want 3", report.MaxOwnedDepth)
	}
	want := []Edge{
		{From: "Document", Field: "Root", To: "Section", Policy: Owned},
		{From: "Paragraph", Field: "Section", To: "Section", Policy: Weak},
		{From: "Section", Field: "First", To: "Paragraph", Policy: Owned},
		{From: "Section", Field: "Owner", To: "Document", Policy: Weak},
	}
	for i := range want {
		got := report.Edges[i]
		if got.From != want[i].From || got.Field != want[i].Field || got.To != want[i].To || got.Policy != want[i].Policy {
			t.Errorf("edge[%d] = %#v, want %#v", i, got, want[i])
		}
	}
}

func TestStrongCycleIsRejectedAtResponsibleEdge(t *testing.T) {
	fset, pkg := checkFixture(t, "cycle")
	manifest, err := LoadManifest(filepath.Join("testdata", "cycle", "ownership.json"))
	if err != nil {
		t.Fatal(err)
	}
	_, diagnostics := Validate(fset, pkg, manifest)
	text := diagnosticText(diagnostics)
	if !strings.Contains(text, "cycle.go:") || !strings.Contains(text, "strong ownership cycle:") || !strings.Contains(text, "Left.Right->Right") || !strings.Contains(text, "Right.Left->Left") {
		t.Fatalf("cycle diagnostic = %q", text)
	}
}

func TestUnannotatedPointersAreRejected(t *testing.T) {
	fset, pkg := checkFixture(t, "missing")
	manifest, err := LoadManifest(filepath.Join("testdata", "missing", "ownership.json"))
	if err != nil {
		t.Fatal(err)
	}
	_, diagnostics := Validate(fset, pkg, manifest)
	text := diagnosticText(diagnostics)
	for _, reason := range []string{
		"pointer field Parent.Child has no ownership policy",
		"function Escape uses pointers but has no ownership contract",
	} {
		if !strings.Contains(text, reason) {
			t.Errorf("diagnostics %q do not contain %q", text, reason)
		}
	}
}

func TestForeignCallCannotRetainBorrow(t *testing.T) {
	fset, pkg := checkFixture(t, "foreign_retain")
	manifest, err := LoadManifest(filepath.Join("testdata", "foreign_retain", "ownership.json"))
	if err != nil {
		t.Fatal(err)
	}
	_, diagnostics := Validate(fset, pkg, manifest)
	text := diagnosticText(diagnostics)
	if !strings.Contains(text, "foreign.go:") || !strings.Contains(text, "foreign function Foreign may retain borrowed parameter resource") {
		t.Fatalf("foreign retention diagnostic = %q", text)
	}
}

func TestByteSlicesRequireExplicitOwnership(t *testing.T) {
	fset, pkg := checkFixture(t, "slice_missing")
	manifest, err := LoadManifest(filepath.Join("testdata", "slice_missing", "ownership.json"))
	if err != nil {
		t.Fatal(err)
	}
	_, diagnostics := Validate(fset, pkg, manifest)
	text := diagnosticText(diagnostics)
	for _, reason := range []string{
		"byte-slice field Packet.Data has no ownership policy",
		"byte-slice result Store[0] requires owned policy",
	} {
		if !strings.Contains(text, "slice.go:") || !strings.Contains(text, reason) {
			t.Errorf("diagnostics %q do not contain a source position and %q", text, reason)
		}
	}
}

func TestCABIExportRejectsManagedReferences(t *testing.T) {
	fset, pkg := checkFixture(t, "export_invalid")
	manifest, err := LoadManifest(filepath.Join("testdata", "export_invalid", "ownership.json"))
	if err != nil {
		t.Fatal(err)
	}
	_, diagnostics := Validate(fset, pkg, manifest)
	text := diagnosticText(diagnostics)
	for _, reason := range []string{
		"C ABI export Leak parameter value requires a built-in fixed-width scalar type",
		"C ABI constructor Leak result type Box has no opaque-handle release contract",
		"C ABI export Scalar uses reserved C identifier \"int\"",
	} {
		if !strings.Contains(text, "export.go:") || !strings.Contains(text, reason) {
			t.Errorf("diagnostics %q do not contain a source position and %q", text, reason)
		}
	}
}

func TestMapsRequireExplicitOwnership(t *testing.T) {
	fset, pkg := checkFixture(t, "map_missing")
	manifest, err := LoadManifest(filepath.Join("testdata", "map_missing", "ownership.json"))
	if err != nil {
		t.Fatal(err)
	}
	_, diagnostics := Validate(fset, pkg, manifest)
	text := diagnosticText(diagnostics)
	for _, reason := range []string{
		"map field Index.Values has no ownership policy",
		"map result Snapshot[0] requires owned policy",
	} {
		if !strings.Contains(text, "map.go:") || !strings.Contains(text, reason) {
			t.Errorf("diagnostics %q do not contain a source position and %q", text, reason)
		}
	}
}

func checkFixture(t *testing.T, name string) (*token.FileSet, *types.Package) {
	t.Helper()
	dir := filepath.Join("testdata", name)
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	fset := token.NewFileSet()
	var files []*ast.File
	for _, entry := range entries {
		if filepath.Ext(entry.Name()) != ".go" || strings.HasSuffix(entry.Name(), "_test.go") {
			continue
		}
		file, err := parser.ParseFile(fset, filepath.Join(dir, entry.Name()), nil, parser.AllErrors)
		if err != nil {
			t.Fatal(err)
		}
		files = append(files, file)
	}
	conf := types.Config{GoVersion: "go1.23", Sizes: types.SizesFor("gc", "amd64")}
	pkg, err := conf.Check(name, fset, files, nil)
	if err != nil {
		t.Fatal(err)
	}
	return fset, pkg
}

func diagnosticText(diagnostics []Diagnostic) string {
	var result strings.Builder
	for _, diagnostic := range diagnostics {
		result.WriteString(diagnostic.Error())
		result.WriteByte('\n')
	}
	return result.String()
}
