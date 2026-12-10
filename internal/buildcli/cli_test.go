package buildcli

import (
	"bytes"
	"context"
	"errors"
	"flag"
	"reflect"
	"strings"
	"testing"
)

func TestBuildArgumentOrderingAndDelimiter(t *testing.T) {
	for _, args := range [][]string{
		{"-o", "app", "-I", "include space", "-I=other", "main.kirsrc"},
		{"main.kirsrc", "-o", "app", "-I", "include space", "-I=other"},
		{"-I", "include space", "main.kirsrc", "-o=app", "-I", "other"},
	} {
		f := flag.NewFlagSet("test", flag.ContinueOnError)
		out := f.String("o", "", "")
		var dirs paths
		f.Var(&dirs, "I", "")
		source, err := parse(f, args)
		if err != nil || source != "main.kirsrc" || *out != "app" || !reflect.DeepEqual([]string(dirs), []string{"include space", "other"}) {
			t.Fatal(args, source, out, dirs, err)
		}
	}
	f := flag.NewFlagSet("test", flag.ContinueOnError)
	if source, err := parse(f, []string{"--", "-file.kirsrc"}); err != nil || source != "-file.kirsrc" {
		t.Fatal("dash filename", source, err)
	}
	if _, err := parse(f, []string{"--", "main.kirsrc", "-o", "app"}); err == nil {
		t.Fatal("delimiter did not protect remaining positional arguments")
	}
}

func TestBuildHelpAndInvalidInputs(t *testing.T) {
	var log bytes.Buffer
	if err := Run(context.Background(), []string{"-h"}, &log); !errors.Is(err, flag.ErrHelp) || !strings.Contains(log.String(), "pomec build") {
		t.Fatal(err, log.String())
	}
	for _, args := range [][]string{nil, {"main.kirsrc"}, {"main.kirsrc", "extra"}, {"-o"}, {"-unknown"}, {"-timeout", "0s", "main.kirsrc"}, {"-box-slots", "-2", "main.kirsrc"}, {"-box-slots", "4097", "main.kirsrc"}, {"-o", "app", "-"}, {"-target", "aarch64", "main.kirsrc"}} {
		if err := Run(context.Background(), args, &bytes.Buffer{}); err == nil {
			t.Fatal("invalid invocation accepted", args)
		}
	}
}

func TestRunSharesBuildOptionsAndSeparatesProgramArguments(t *testing.T) {
	args := []string{"main.kirsrc", "-frontend", "checked", "-koichiro", "checker", "-O", "0", "-box-slots", "8", "-I", "with spaces", "-run-timeout", "1s", "--", "-o", "literal output", "--help", "$(literal)"}
	o, err := Parse("run", args, &bytes.Buffer{})
	if err != nil || o.Native.Source.SourceFile != "main.kirsrc" || o.Native.Source.Frontend != "checked" || o.Native.Koichiro != "checker" || o.Native.Optimize != 0 || o.Native.Source.BoxSlots == nil || *o.Native.Source.BoxSlots != 8 || o.Native.Output != "" {
		t.Fatal("run did not preserve build options", o, err)
	}
	if !reflect.DeepEqual(o.ProgramArgs, []string{"-o", "literal output", "--help", "$(literal)"}) || len(o.Native.IncludeDirs) != 1 || o.Native.IncludeDirs[0] != "with spaces" {
		t.Fatal("program arguments were interpreted as compiler options", o)
	}
	for _, args := range [][]string{{"-o", "app", "main.kirsrc"}, {"main.kirsrc", "arg"}, {"--", "main.kirsrc"}, {"-run-timeout", "-1s", "main.kirsrc"}, {"-timeout", "0s", "main.kirsrc"}} {
		if _, err := Parse("run", args, &bytes.Buffer{}); err == nil {
			t.Fatal("invalid run invocation accepted", args)
		}
	}
}
