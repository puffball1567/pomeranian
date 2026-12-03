package emitcli

import (
	"bytes"
	"context"
	"errors"
	"flag"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestEmitHelpAndFailurePreservesArtifact(t *testing.T) {
	var output, log bytes.Buffer
	if err := Run(context.Background(), []string{"-h"}, &output, &log); !errors.Is(err, flag.ErrHelp) || !strings.Contains(log.String(), "Usage: pomec emit") {
		t.Fatal("emit help", err, log.String())
	}
	path := filepath.Join(t.TempDir(), "generated.cpp")
	os.WriteFile(path, []byte("old artifact"), 0600)
	if err := Run(context.Background(), []string{"-frontend", "missing-frontend", "-o", path, "input.kirsrc"}, &output, &log); err == nil {
		t.Fatal("missing frontend accepted")
	}
	data, _ := os.ReadFile(path)
	if string(data) != "old artifact" || output.Len() != 0 {
		t.Fatal("failed generation published an output")
	}
	if err := Run(context.Background(), []string{"-header", "-o", path, "input.kirsrc"}, &output, &log); err == nil {
		t.Fatal("header without library accepted")
	}
}
