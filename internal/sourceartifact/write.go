// Package sourceartifact atomically writes explicitly requested source outputs.
package sourceartifact

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

func Write(ctx context.Context, path string, parts [][]byte, protected []string) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	absolute, err := filepath.Abs(path)
	if err != nil {
		return err
	}
	check := func() error {
		switch strings.ToLower(filepath.Ext(absolute)) {
		case ".pome", ".kirsrc", ".km":
			return fmt.Errorf("emission output cannot replace a Pomeranian source filename")
		}
		info, err := os.Lstat(absolute)
		if os.IsNotExist(err) {
			return nil
		}
		if err != nil {
			return err
		}
		if !info.Mode().IsRegular() || info.Mode()&0111 != 0 {
			return fmt.Errorf("emission output must be a regular nonexecutable file")
		}
		for _, input := range protected {
			if input == "" {
				continue
			}
			source, err := os.Stat(input)
			if err == nil && os.SameFile(info, source) {
				return fmt.Errorf("emission output aliases a source/configuration/catalog/header input")
			}
		}
		return nil
	}
	if err = check(); err != nil {
		return err
	}
	if err = os.MkdirAll(filepath.Dir(absolute), 0755); err != nil {
		return err
	}
	f, err := os.CreateTemp(filepath.Dir(absolute), ".pomec-emit-")
	if err != nil {
		return err
	}
	defer os.Remove(f.Name())
	for _, data := range parts {
		if _, err = f.Write(data); err != nil {
			f.Close()
			return err
		}
	}
	if err = f.Chmod(0644); err != nil {
		f.Close()
		return err
	}
	if err = f.Close(); err != nil {
		return err
	}
	if err = ctx.Err(); err != nil {
		return err
	}
	if err = check(); err != nil {
		return err
	}
	return os.Rename(f.Name(), absolute)
}
