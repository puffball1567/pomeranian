package sourceartifact

import (
	"context"
	"os"
	"path/filepath"
	"testing"
)

func TestAtomicReplacementAndProtectedFiles(t *testing.T) {
	root := t.TempDir()
	output := filepath.Join(root, "generated.cpp")
	if err := os.WriteFile(output, []byte("old"), 0600); err != nil {
		t.Fatal(err)
	}
	if err := Write(context.Background(), output, [][]byte{[]byte("prefix"), []byte("body")}, nil); err != nil {
		t.Fatal(err)
	}
	got, _ := os.ReadFile(output)
	if string(got) != "prefixbody" {
		t.Fatal("segmented output was not preserved")
	}
	for _, mode := range []string{"protected", "link", "hardlink", "executable", "directory", "source-extension", "pome-extension", "cancel"} {
		t.Run(mode, func(t *testing.T) {
			root := t.TempDir()
			input := filepath.Join(root, "input")
			os.WriteFile(input, []byte("preserved input"), 0600)
			output := filepath.Join(root, "out.cpp")
			ctx := context.Background()
			switch mode {
			case "protected":
				output = input
			case "link":
				os.Symlink(input, output)
			case "hardlink":
				if err := os.Link(input, output); err != nil {
					t.Fatal(err)
				}
			case "executable":
				os.WriteFile(output, []byte("program"), 0700)
			case "directory":
				os.Mkdir(output, 0700)
			case "source-extension":
				output = filepath.Join(root, "another.kirsrc")
			case "pome-extension":
				output = filepath.Join(root, "another.pome")
			case "cancel":
				var cancel context.CancelFunc
				ctx, cancel = context.WithCancel(ctx)
				cancel()
			}
			if err := Write(ctx, output, [][]byte{[]byte("new")}, []string{input}); err == nil {
				t.Fatal("unsafe output accepted", mode)
			}
			got, _ := os.ReadFile(input)
			if string(got) != "preserved input" {
				t.Fatal("input overwritten")
			}
			staged, _ := filepath.Glob(filepath.Join(root, ".pomec-emit-*"))
			if len(staged) != 0 {
				t.Fatal("output staging leaked")
			}
		})
	}
}
