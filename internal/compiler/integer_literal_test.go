package compiler

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestUnsignedConstantBoundaries(t *testing.T) {
	t.Run("maximum uint64 is emitted with a Nim suffix", func(t *testing.T) {
		root := t.TempDir()
		writeUnsignedConstantModule(t, root, "func Result() uint64 { return 18446744073709551615 }")
		result, diagnostics := CompileDir(root)
		if len(diagnostics) != 0 {
			t.Fatalf("CompileDir diagnostics:\n%s", formatDiagnostics(diagnostics))
		}
		if !strings.Contains(string(result.NimSource), "18446744073709551615'u64") {
			t.Fatalf("generated Nim is missing the uint64 suffix:\n%s", result.NimSource)
		}
	})

	for _, test := range []struct {
		name   string
		body   string
		reason string
	}{
		{"negative uint64", "func Result() uint64 { return -1 }", "uint64"},
		{"uint16 overflow", "func Result() uint16 { return 65536 }", "uint16"},
		{"uint16 conversion overflow", "func Result() uint16 { return uint16(65536) }", "uint16"},
		{"uint64 overflow", "func Result() uint64 { return 18446744073709551616 }", "uint64"},
	} {
		t.Run(test.name, func(t *testing.T) {
			root := t.TempDir()
			writeUnsignedConstantModule(t, root, test.body)
			_, diagnostics := CompileDir(root)
			formatted := formatDiagnostics(diagnostics)
			if len(diagnostics) == 0 || !strings.Contains(formatted, test.reason) || !strings.Contains(formatted, "overflows") {
				t.Fatalf("CompileDir diagnostics = %q, want type %q and overflow", formatted, test.reason)
			}
		})
	}
}

func writeUnsignedConstantModule(t *testing.T, root, body string) {
	t.Helper()
	files := map[string]string{
		"go.mod":   "module unsignedconstant.test\n\ngo 1.23\n",
		"input.go": "package unsignedconstant\n\n" + body + "\n",
	}
	for name, contents := range files {
		if err := os.WriteFile(filepath.Join(root, name), []byte(contents), 0o600); err != nil {
			t.Fatal(err)
		}
	}
}
