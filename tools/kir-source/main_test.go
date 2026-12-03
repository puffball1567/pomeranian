package main

import (
	"bytes"
	"strings"
	"testing"
)

func TestArguments(t *testing.T) {
	for _, args := range [][]string{{}, {"-frontend", "missing", "-emit", "go"}, {"-frontend", "missing", "-timeout", "0s"}, {"-frontend", "missing", "a", "b"}, {"-frontend", "missing", "-header"}, {"-frontend", "missing", "-freestanding-max-call-depth", "2"}, {"-unknown"}} {
		var out, errout bytes.Buffer
		if err := run(args, strings.NewReader(""), &out, &errout); err == nil || out.Len() != 0 {
			t.Fatalf("accepted %v", args)
		}
	}
}
