package nativebuild

import (
	"context"
	"fmt"
	"io"
	"os"
	"os/exec"
)

// Check validates a hosted program or library without object generation,
// linking or execution. Native syntax analysis still follows the Koichiro gate.
func Check(ctx context.Context, o Options, log io.Writer) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	if err := o.prepare(false, false); err != nil {
		return err
	}
	work, err := os.MkdirTemp("", "pomec-check-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(work)
	unit, err := checkSource(ctx, o, work, log)
	if err != nil {
		return err
	}
	args := append([]string{}, unit.flags...)
	args = append(args, "-Wall", "-Wextra", "-Werror", "-fsyntax-only", unit.path)
	cmd := exec.CommandContext(ctx, o.CXX, args...)
	cmd.Dir, cmd.Stdout, cmd.Stderr = work, log, log
	if err = cmd.Run(); err != nil {
		if ctx.Err() != nil {
			return fmt.Errorf("native syntax check: %w", ctx.Err())
		}
		return fmt.Errorf("native syntax check: %w", err)
	}
	if err = unchanged(unit.path, unit.digest); err != nil {
		return err
	}
	return ctx.Err()
}
