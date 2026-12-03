package main

import (
	"bytes"
	"errors"
	"flag"
	"testing"
)

func TestHelpAndInvalidArguments(t *testing.T) {
	var out, diag bytes.Buffer
	if err := run([]string{"-h"}, &out, &diag); !errors.Is(err, flag.ErrHelp) || out.Len() != 0 || diag.Len() == 0 {
		t.Fatal("help", err)
	}
	for _, args := range [][]string{nil, {"extra"}, {"-timeout", "0s"}, {"-unknown"}} {
		out.Reset()
		diag.Reset()
		if err := run(args, &out, &diag); err == nil || out.Len() != 0 {
			t.Fatal("invalid invocation emitted candidate status", args, err)
		}
	}
}
