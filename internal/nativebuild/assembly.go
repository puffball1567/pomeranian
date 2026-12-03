package nativebuild

import (
	"context"
	"fmt"
	"io"
	"os"
	"path/filepath"
)

// Assembly produces host assembly from the same checked unit used by Build.
func Assembly(ctx context.Context, o Options, log io.Writer) ([]byte, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	if err := o.prepare(false, true); err != nil {
		return nil, err
	}
	work, err := os.MkdirTemp("", "pomec-asm-")
	if err != nil {
		return nil, err
	}
	defer os.RemoveAll(work)
	unit, err := checkSource(ctx, o, work, log)
	if err != nil {
		return nil, err
	}
	path := filepath.Join(work, "program.s")
	if err = compile(ctx, o.CXX, work, unit, path, []string{"-S"}, log); err != nil {
		return nil, err
	}
	const limit = 64 << 20
	info, err := os.Lstat(path)
	if err != nil || !info.Mode().IsRegular() || info.Size() == 0 || info.Size() > limit {
		return nil, fmt.Errorf("native compiler must produce an assembly file of at most 64 MiB")
	}
	file, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer file.Close()
	data, err := io.ReadAll(io.LimitReader(file, limit+1))
	if err != nil {
		return nil, err
	}
	if len(data) == 0 || len(data) > limit {
		return nil, fmt.Errorf("invalid assembly size")
	}
	return data, ctx.Err()
}
