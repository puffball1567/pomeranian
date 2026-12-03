package sourcecli

import (
	"bytes"
	"errors"
	"flag"
	"strings"
	"testing"
)

func TestCommandNamesShareOptions(t *testing.T) {
	var canonical string
	for _, name := range []string{"pomec", "pomeranian", "hakuryu", "kir-source"} {
		var out, diagnostics bytes.Buffer
		err := Run(name, []string{"-h"}, strings.NewReader(""), &out, &diagnostics)
		if !errors.Is(err, flag.ErrHelp) || out.Len() != 0 {
			t.Fatalf("%s help: %v, stdout=%q", name, err, out.String())
		}
		label := "Usage of " + name + ":\n"
		if !strings.HasPrefix(diagnostics.String(), label) {
			t.Fatalf("%s: incorrect help label: %q", name, diagnostics.String())
		}
		options := strings.TrimPrefix(diagnostics.String(), label)
		if canonical == "" {
			canonical = options
		} else if options != canonical {
			t.Fatalf("%s options differ from pomeranian", name)
		}
	}
}

func TestCommandNamesShareFailures(t *testing.T) {
	for _, args := range [][]string{
		{}, {"-frontend", "missing", "-emit", "go"},
		{"-frontend", "missing", "-timeout", "0s"},
		{"-frontend", "missing", "a", "b"},
		{"-frontend", "missing", "-header"},
		{"-frontend", "missing", "-freestanding-max-call-depth", "2"},
	} {
		var canonical string
		for _, name := range []string{"pomec", "pomeranian", "hakuryu", "kir-source"} {
			var out, diagnostics bytes.Buffer
			err := Run(name, args, strings.NewReader(""), &out, &diagnostics)
			if err == nil || out.Len() != 0 {
				t.Fatalf("%s %v: %v, stdout=%q", name, args, err, out.String())
			}
			if canonical == "" {
				canonical = err.Error()
			} else if err.Error() != canonical {
				t.Fatalf("%v: %s error differs from pomeranian", args, name)
			}
		}
	}
}
