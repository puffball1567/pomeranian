// Package initcli creates the minimal files required for a Pomeranian project.
package initcli

import (
	"context"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
)

const mainSource = "function result(): int64 {\n  return 42;\n}\n"
const mainFilename = "main.pome"
const projectFile = "{\n  \"version\": 1,\n  \"entry\": \"" + mainFilename + "\",\n  \"output\": \"build/main\"\n}\n"

func Run(ctx context.Context, args []string, output, diagnostics io.Writer) error {
	f := flag.NewFlagSet("pomec init", flag.ContinueOnError)
	f.SetOutput(diagnostics)
	f.Usage = func() { fmt.Fprintln(diagnostics, "Usage: pomec init [directory]") }
	if err := f.Parse(args); err != nil {
		return err
	}
	dir := "."
	if f.NArg() == 1 && f.Arg(0) != "" {
		dir = f.Arg(0)
	} else if f.NArg() != 0 {
		return fmt.Errorf("init accepts one optional directory")
	}
	if err := createProject(ctx, dir); err != nil {
		return err
	}
	_, err := fmt.Fprintf(output, "Created %s and %s\n", filepath.Join(dir, "pomec.json"), filepath.Join(dir, mainFilename))
	return err
}

func createProject(ctx context.Context, dir string) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	files := []struct{ name, contents string }{{mainFilename, mainSource}, {"pomec.json", projectFile}}
	for _, file := range files {
		path := filepath.Join(dir, file.name)
		if _, err := os.Lstat(path); err == nil {
			return fmt.Errorf("init would replace %s", path)
		} else if !os.IsNotExist(err) {
			return err
		}
	}
	if err := os.MkdirAll(dir, 0755); err != nil {
		return err
	}
	stage, err := os.MkdirTemp(dir, ".pomec-init-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(stage)
	for _, file := range files {
		if err := os.WriteFile(filepath.Join(stage, file.name), []byte(file.contents), 0644); err != nil {
			return err
		}
	}
	for i, file := range files {
		err := ctx.Err()
		if err == nil {
			err = os.Link(filepath.Join(stage, file.name), filepath.Join(dir, file.name))
		}
		if err != nil {
			for _, published := range files[:i] {
				// Only remove the file this invocation actually published.
				path := filepath.Join(dir, published.name)
				if staged, e := os.Stat(filepath.Join(stage, published.name)); e == nil {
					if current, e := os.Lstat(path); e == nil && os.SameFile(staged, current) {
						os.Remove(path)
					}
				}
			}
			return err
		}
	}
	return nil
}
