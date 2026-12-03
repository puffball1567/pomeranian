package initcli

import (
	"context"
	"encoding/json"
	"io"
	"os"
	"path/filepath"
	"testing"
)

func TestProjectUsesPomeSource(t *testing.T) {
	dir := t.TempDir()
	if err := Run(context.Background(), []string{dir}, io.Discard, io.Discard); err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(filepath.Join(dir, "pomec.json"))
	if err != nil {
		t.Fatal(err)
	}
	var config struct{ Entry string }
	if err := json.Unmarshal(data, &config); err != nil || config.Entry != "main.pome" {
		t.Fatalf("project entry = %q, %v", config.Entry, err)
	}
	if _, err := os.Stat(filepath.Join(dir, config.Entry)); err != nil {
		t.Fatal(err)
	}
}
