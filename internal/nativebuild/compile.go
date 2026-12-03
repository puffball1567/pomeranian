package nativebuild

import (
	"context"
	"fmt"
	"io"
	"os/exec"
)

func compile(ctx context.Context, compiler, work string, unit checkedUnit, output string, extra []string, log io.Writer) error {
	args := append([]string{}, unit.flags...)
	args = append(args, "-Wall", "-Wextra", "-Werror", unit.path, "-o", output)
	args = append(args, extra...)
	cmd := exec.CommandContext(ctx, compiler, args...)
	cmd.Dir, cmd.Stdout, cmd.Stderr = work, log, log
	if err := cmd.Run(); err != nil {
		if ctx.Err() != nil {
			return fmt.Errorf("native compilation: %w", ctx.Err())
		}
		return fmt.Errorf("native compilation: %w", err)
	}
	return unchanged(unit.path, unit.digest)
}
