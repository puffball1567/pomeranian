package compiler

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"
)

func TestDependencyLinkNamesAreIndependentOfProjectLocation(t *testing.T) {
	compile := func(root string) []byte {
		t.Helper()
		files := map[string]string{
			"go.mod": "module example.com/stable\n\ngo 1.23\n",
			"entry/entry.go": `package entry

import (
	"example.com/stable/left"
	"example.com/stable/right"
)

func Result() int32 { return left.Value() + right.Value() }
`,
			"left/value.go": `package left
type hidden struct{}
func (hidden) value() int32 { return int32(20) }
func Value() int32 { var item hidden; return item.value() }
`,
			"right/value.go": `package right
type hidden struct{}
func (hidden) value() int32 { return int32(22) }
func Value() int32 { var item hidden; return item.value() }
`,
		}
		for name, contents := range files {
			path := filepath.Join(root, name)
			if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(path, []byte(contents), 0o600); err != nil {
				t.Fatal(err)
			}
		}
		result, diagnostics := CompileDir(filepath.Join(root, "entry"))
		if len(diagnostics) != 0 {
			t.Fatalf("CompileDir diagnostics:\n%s", formatDiagnostics(diagnostics))
		}
		return result.NimSource
	}

	first := compile(filepath.Join(t.TempDir(), "first"))
	second := compile(filepath.Join(t.TempDir(), "second"))
	if !bytes.Equal(first, second) {
		t.Fatalf("generated dependency link names depend on the project location:\n--- first ---\n%s\n--- second ---\n%s", first, second)
	}
}
