// Package testcli runs explicitly selected Pomeranian test programs.
package testcli

import (
	"context"
	"fmt"
	"go-to-nim/internal/buildcli"
	"go-to-nim/internal/nativerun"
	"io"
)

func Run(ctx context.Context, args []string, output, diagnostics io.Writer) error {
	o, err := buildcli.Parse("test", args, diagnostics)
	if err != nil {
		return err
	}
	passed := 0
	for _, source := range o.TestSources {
		if err := ctx.Err(); err != nil {
			return err
		}
		o.Native.Source.SourceFile = source
		err := nativerun.Run(ctx, nativerun.Options{
			Build: o.Native, BuildTimeout: o.BuildTimeout, RunTimeout: o.RunTimeout,
		}, nil, output, diagnostics)
		if ctx.Err() != nil {
			return ctx.Err()
		}
		if err != nil {
			if _, writeErr := fmt.Fprintf(diagnostics, "FAIL %s: %v\n", source, err); writeErr != nil {
				return writeErr
			}
			continue
		}
		if _, err := fmt.Fprintln(diagnostics, "PASS", source); err != nil {
			return err
		}
		passed++
	}
	if passed != len(o.TestSources) {
		return fmt.Errorf("%d of %d test programs passed", passed, len(o.TestSources))
	}
	_, err = fmt.Fprintf(diagnostics, "%d test programs passed\n", passed)
	return err
}
