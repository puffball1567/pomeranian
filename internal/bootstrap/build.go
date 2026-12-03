// Package bootstrap builds a checked, self-contained Pomeranian command bundle.
package bootstrap

import (
	"context"
	"fmt"
	"go-to-nim/internal/buildinfo"
	"go-to-nim/internal/bundle"
	"go-to-nim/internal/kenbigate"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"time"
)

type Options struct {
	Root   string
	Output string
	Kenbi  string
	CXX    string
	Go     string
}

// Build keeps all generated files in staging until verification and every build
// succeeds. It never downloads tools or overwrites an existing output bundle.
func Build(ctx context.Context, o Options, log io.Writer) error {
	root, err := filepath.Abs(o.Root)
	if err != nil {
		return err
	}
	if _, err = os.Stat(filepath.Join(root, "go.mod")); err != nil {
		return fmt.Errorf("repository root: %w", err)
	}
	if o.Output == "" {
		o.Output = filepath.Join(root, "build", "pomeranian")
	}
	output, err := filepath.Abs(o.Output)
	if err != nil {
		return err
	}
	if _, err = os.Lstat(output); err == nil {
		return fmt.Errorf("output already exists; choose a new -out directory")
	} else if !os.IsNotExist(err) {
		return err
	}
	if o.Kenbi == "" {
		return fmt.Errorf("-kenbi or KIR_KENBI is required; native checks cannot be skipped")
	}
	if o.CXX == "" {
		o.CXX = "clang++"
	}
	if o.Go == "" {
		o.Go = "go"
	}
	for _, tool := range []*string{&o.Kenbi, &o.CXX, &o.Go} {
		path, err := exec.LookPath(*tool)
		if err != nil {
			return err
		}
		*tool, err = filepath.Abs(path)
		if err != nil {
			return err
		}
	}
	sources, err := filepath.Glob(filepath.Join(root, "frontend", "cpp", "*.cpp"))
	if err != nil || len(sources) == 0 {
		return fmt.Errorf("frontend implementation missing: %v", err)
	}
	before, err := bundle.SourceDigests(root)
	if err != nil {
		return err
	}
	toolsBefore, err := toolDigests(o)
	if err != nil {
		return err
	}
	if err = os.MkdirAll(filepath.Dir(output), 0755); err != nil {
		return err
	}
	stage, err := os.MkdirTemp(filepath.Dir(output), ".pomeranian-build-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(stage)
	scratch, err := os.MkdirTemp("", "pomeranian-bootstrap-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(scratch)
	gateCtx, cancel := context.WithTimeout(ctx, 10*time.Minute)
	summary, err := kenbigate.Verify(gateCtx, kenbigate.Options{Tool: o.Kenbi, Files: sources, WorkDir: scratch, ClangFlags: []string{"-std=c++20", "-I" + filepath.Join(root, "frontend", "cpp")}})
	cancel()
	if err != nil {
		return err
	}
	fmt.Fprintln(log, summary)
	run := func(tool string, args ...string) error {
		cmd := exec.CommandContext(ctx, tool, args...)
		cmd.Dir = root
		cmd.Stdout = log
		cmd.Stderr = log
		if tool == o.Go {
			cmd.Env = append(os.Environ(), "GOTOOLCHAIN=local", "GOWORK=off", "GOFLAGS=", "GOOS="+runtime.GOOS, "GOARCH="+runtime.GOARCH)
		}
		if err := cmd.Run(); err != nil {
			return fmt.Errorf("build %s: %w", filepath.Base(tool), err)
		}
		return nil
	}
	fmt.Fprintln(log, "Building checked C++ frontend...")
	flags := []string{"-std=c++20", "-Wall", "-Wextra", "-Werror", "-O1", "-gdwarf-4"}
	args := append(append([]string{}, flags...), sources...)
	args = append(args, "-o", filepath.Join(stage, "pomeranian-frontend"))
	if err = run(o.CXX, args...); err != nil {
		return err
	}
	for _, name := range []string{buildinfo.CompilerCommand, "pomeranian-bindings"} {
		fmt.Fprintln(log, "Building", name+"...")
		if err = run(o.Go, "build", "-buildvcs=false", "-trimpath", "-ldflags=-X=go-to-nim/internal/buildinfo.Version="+buildinfo.Version, "-o", filepath.Join(stage, name), "./tools/"+name); err != nil {
			return err
		}
	}
	after, err := bundle.SourceDigests(root)
	if err != nil {
		return err
	}
	if !bundle.SameDigests(before, after) {
		return fmt.Errorf("source inventory changed during verification/build; retry with stable inputs")
	}
	toolsAfter, err := toolDigests(o)
	if err != nil {
		return err
	}
	if !bundle.SameDigests(toolsBefore, toolsAfter) {
		return fmt.Errorf("build tools changed during verification/build")
	}
	if err = writeManifest(stage, before, toolsBefore, flags, summary); err != nil {
		return err
	}
	// Check once more just before rename; another bundle must not be replaced.
	if _, err = os.Lstat(output); err == nil {
		return fmt.Errorf("output appeared during build")
	} else if !os.IsNotExist(err) {
		return err
	}
	if err = os.Rename(stage, output); err != nil {
		return err
	}
	fmt.Fprintln(log, "Built Pomeranian", buildinfo.Version, "in", output)
	return nil
}
