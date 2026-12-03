package main

import (
	"context"
	"flag"
	"fmt"
	"go-to-nim/internal/bindingcli"
	"go-to-nim/internal/buildcli"
	"go-to-nim/internal/buildinfo"
	"go-to-nim/internal/checkcli"
	"go-to-nim/internal/depscli"
	"go-to-nim/internal/doctorcli"
	"go-to-nim/internal/emitcli"
	"go-to-nim/internal/fmtcli"
	"go-to-nim/internal/initcli"
	"go-to-nim/internal/runcli"
	"go-to-nim/internal/sourcecli"
	"go-to-nim/internal/testcli"
	"io"
)

func runContext(ctx context.Context, args []string, stdin io.Reader, stdout, stderr io.Writer) error {
	if len(args) == 0 {
		return sourcecli.Run(buildinfo.CompilerCommand, args, stdin, stdout, stderr)
	}
	switch args[0] {
	case "build":
		return buildcli.Run(ctx, args[1:], stderr)
	case "run":
		return runcli.Run(ctx, args[1:], stdin, stdout, stderr)
	case "check":
		return checkcli.Run(ctx, args[1:], stderr)
	case "emit":
		return emitcli.Run(ctx, args[1:], stdout, stderr)
	case "doctor":
		return doctorcli.Run(ctx, args[1:], stdout, stderr)
	case "init":
		return initcli.Run(ctx, args[1:], stdout, stderr)
	case "test":
		return testcli.Run(ctx, args[1:], stdout, stderr)
	case "fmt":
		return fmtcli.Run(ctx, args[1:], stdout, stderr)
	case "bindings":
		return bindingcli.RunNamed(ctx, "pomec bindings", args[1:], stdout, stderr)
	case "deps":
		return depscli.Run(ctx, args[1:], stdout, stderr)
	case "version":
		if len(args) != 1 {
			return fmt.Errorf("version accepts no arguments")
		}
		_, err := fmt.Fprintln(stdout, buildinfo.CompilerCommand+" "+buildinfo.Version)
		return err
	case "help":
		if len(args) == 1 {
			return help(stdout)
		}
		if len(args) != 2 {
			return fmt.Errorf("usage: pomec help [command]")
		}
		if args[1] == "version" {
			_, err := fmt.Fprintln(stdout, "Usage: pomec version")
			return err
		}
		switch args[1] {
		case "build", "run", "check", "emit", "doctor", "init", "test", "fmt", "bindings", "deps":
			return runContext(ctx, []string{args[1], "-h"}, stdin, stdout, stdout)
		default:
			return fmt.Errorf("unknown help command %q", args[1])
		}
	case "-h", "--help":
		if len(args) == 1 {
			if err := help(stderr); err != nil {
				return err
			}
			return flag.ErrHelp
		}
	}
	return sourcecli.Run(buildinfo.CompilerCommand, args, stdin, stdout, stderr)
}

func help(output io.Writer) error {
	_, err := fmt.Fprint(output, `Usage of pomec:
  pomec build [options] source.kirsrc       Build a checked executable or object
  pomec run [options] source.kirsrc [-- …]  Build, execute and remove temporary files
  pomec check [options] source.kirsrc       Check types, Kenbi and native syntax
  pomec emit [options] source.kirsrc        Emit C++, KIR or host assembly
  pomec doctor [options]                   Inspect the selected toolchain
  pomec init [directory]                   Create a minimal project
  pomec test [options] [test.kirsrc …]     Build and run explicit test programs
  pomec fmt [-check|-w] source.kirsrc      Format source whitespace
  pomec bindings -plan selections.json     Generate a selected C++ binding catalog
  pomec deps [options] source.kirsrc        Report source and catalog dependencies
  pomec version                            Print the compiler version
  pomec help [command]                     Show help without running tools

build, run, check, emit, test, deps and doctor accept -project <pomec.json>.
Use pomec help <command> for flags. Legacy source-generation flags remain
available directly, for example pomec -emit kir source.kirsrc.
`)
	return err
}
