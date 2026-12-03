package nativebuild

import (
	"bytes"
	"context"
	"encoding/json"
	"os"
	"reflect"
	"testing"
)

func TestCheckVerifiesBeforeSyntaxAndCreatesNoOutput(t *testing.T) {
	o, calls := fixture(t)
	o.Output = ""
	scratch := t.TempDir()
	t.Setenv("TMPDIR", scratch)
	if err := Check(context.Background(), o, &bytes.Buffer{}); err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(phases(t, calls), []string{"frontend", "control", "check", "cxx"}) {
		t.Fatal("syntax checker ran before verification", phases(t, calls))
	}
	raw, _ := os.ReadFile(calls)
	for _, line := range bytes.Split(bytes.TrimSpace(raw), []byte("\n")) {
		var call struct {
			Phase string
			Args  []string
		}
		json.Unmarshal(line, &call)
		found := false
		for _, arg := range call.Args {
			if arg == "-o" {
				t.Fatal("check requested a compiler output file", call)
			}
			found = found || arg == "-fsyntax-only"
		}
		if call.Phase == "cxx" && !found {
			t.Fatal("check did not select syntax-only compilation")
		}
	}
	entries, err := os.ReadDir(scratch)
	if err != nil || len(entries) != 0 {
		t.Fatal("check scratch leaked", entries, err)
	}
}

func TestCheckRejectsFindingsAndNativeSyntaxFailure(t *testing.T) {
	for _, mode := range []string{"finding", "missing-control", "compile-fails", "compiler-mutates"} {
		t.Run(mode, func(t *testing.T) {
			o, calls := fixture(t)
			o.Output = ""
			t.Setenv("POMEC_NATIVE_CASE", mode)
			scratch := t.TempDir()
			t.Setenv("TMPDIR", scratch)
			if err := Check(context.Background(), o, &bytes.Buffer{}); err == nil {
				t.Fatal("unsuccessful check accepted")
			}
			if mode == "finding" || mode == "missing-control" {
				for _, phase := range phases(t, calls) {
					if phase == "cxx" {
						t.Fatal("native syntax analysis ran after failed verification")
					}
				}
			}
			files, _ := os.ReadDir(scratch)
			if len(files) != 0 {
				t.Fatal("failed check scratch leaked", files)
			}
		})
	}
}
