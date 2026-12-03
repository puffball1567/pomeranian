package bootstrap

import (
	"encoding/json"
	"fmt"
	"go-to-nim/internal/buildinfo"
	"go-to-nim/internal/bundle"
	"os"
	"path/filepath"
	"runtime"
)

func toolDigests(o Options) (map[string]string, error) {
	result := map[string]string{}
	for name, path := range map[string]string{"kenbi": o.Kenbi, "cxx": o.CXX, "go": o.Go} {
		h, err := bundle.Digest(path)
		if err != nil {
			return nil, err
		}
		result[name] = h
	}
	return result, nil
}
func writeManifest(stage string, sources, tools map[string]string, flags []string, summary string) error {
	m := bundle.Manifest{Schema: 1, Product: "Pomeranian", Version: buildinfo.Version, Host: runtime.GOOS + "/" + runtime.GOARCH, FrontendFlags: flags, SourceFiles: sources, Artifacts: map[string]string{}, Tools: tools, KenbiSummary: summary}
	for _, name := range []string{buildinfo.CompilerCommand, "pomeranian-bindings", "pomeranian-frontend"} {
		h, err := bundle.Digest(filepath.Join(stage, name))
		if err != nil {
			return err
		}
		m.Artifacts[name] = h
	}
	b, err := json.MarshalIndent(m, "", "  ")
	if err != nil {
		return err
	}
	if err = os.WriteFile(filepath.Join(stage, "build-manifest.json"), append(b, '\n'), 0644); err != nil {
		return fmt.Errorf("build manifest: %w", err)
	}
	return nil
}
