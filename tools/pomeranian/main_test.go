package main

import (
	"bytes"
	"errors"
	"flag"
	"strings"
	"testing"
)

func TestHelp(t *testing.T) {
	var out, diagnostics bytes.Buffer
	err := run([]string{"-h"}, strings.NewReader(""), &out, &diagnostics)
	if !errors.Is(err, flag.ErrHelp) || out.Len() != 0 || !strings.Contains(diagnostics.String(), "Usage of pomeranian:") {
		t.Fatalf("help: %v, stdout=%q, stderr=%q", err, out.String(), diagnostics.String())
	}
}

func TestArguments(t *testing.T) {
	for _, args := range [][]string{
		{}, {"-frontend", "missing", "-emit", "go"},
		{"-frontend", "missing", "-timeout", "0s"},
		{"-frontend", "missing", "a", "b"},
		{"-frontend", "missing", "-header"},
		{"-frontend", "missing", "-freestanding-max-call-depth", "2"},
		{"-unknown"},
	} {
		var out, diagnostics bytes.Buffer
		if err := run(args, strings.NewReader(""), &out, &diagnostics); err == nil || out.Len() != 0 {
			t.Fatalf("%v: %v %q", args, err, out.String())
		}
	}
}
