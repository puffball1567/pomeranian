package distribution

import (
	"context"
	"os"
	"path/filepath"
	"testing"
)

func TestArchiveRejectsSourceChangedAfterCapture(t *testing.T) {
	for _, contents := range []string{"same size changed", "longer replacement content"} {
		root := t.TempDir()
		path := filepath.Join(root, "README.md")
		os.WriteFile(path, []byte("original contents"), 0600)
		files, err := capture(context.Background(), root)
		if err != nil {
			t.Fatal(err)
		}
		os.WriteFile(path, []byte(contents), 0600)
		if err = writeArchive(context.Background(), filepath.Join(t.TempDir(), "out.tar.gz"), root, "pomeranian-0.1.0-dev", files, nil); err == nil {
			t.Fatal("changed bytes accepted after capture")
		}
	}
}
