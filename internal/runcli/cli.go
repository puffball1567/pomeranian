// Package runcli exposes checked build-and-execute through the canonical CLI.
package runcli

import (
	"context"
	"go-to-nim/internal/buildcli"
	"go-to-nim/internal/nativerun"
	"io"
)

func Run(parent context.Context, args []string, input io.Reader, output, diagnostics io.Writer) error {
	o, err := buildcli.Parse("run", args, diagnostics)
	if err != nil {
		return err
	}
	return nativerun.Run(parent, nativerun.Options{Build: o.Native, BuildTimeout: o.BuildTimeout, RunTimeout: o.RunTimeout, Args: o.ProgramArgs}, input, output, diagnostics)
}
