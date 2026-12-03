// Package buildcli implements the checked hosted native build command.
package buildcli

import (
	"context"
	"fmt"
	"go-to-nim/internal/nativebuild"
	"io"
)

func Run(parent context.Context, args []string, diagnostics io.Writer) error {
	o, err := Parse("build", args, diagnostics)
	if err != nil {
		return err
	}
	ctx, cancel := context.WithTimeout(parent, o.BuildTimeout)
	defer cancel()
	if err = nativebuild.Build(ctx, o.Native, diagnostics); err != nil {
		return err
	}
	_, err = fmt.Fprintln(diagnostics, "Built", o.Native.Output)
	return err
}
