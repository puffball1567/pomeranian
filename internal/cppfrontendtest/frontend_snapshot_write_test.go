package cppfrontendtest

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
)

// Explicit task-local export runs only after the gated ordinary build succeeds.
// Callers keep build inputs immutable; this is not a build attestation.
func writeFrontendSnapshot(dir, sourceDir, compiler, binary string) error {
	if _, err := os.Stat(dir); err == nil {
		return fmt.Errorf("snapshot destination already exists")
	}
	stage, err := os.MkdirTemp(filepath.Dir(dir), ".frontend-snapshot-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(stage)
	m := frontendSnapshot{Version: 1, Flags: frontendBaseFlags(), Sources: map[string]string{}}
	entries, err := os.ReadDir(sourceDir)
	if err != nil {
		return err
	}
	for _, e := range entries {
		if e.IsDir() || filepath.Ext(e.Name()) != ".cpp" && filepath.Ext(e.Name()) != ".hpp" {
			continue
		}
		h, err := frontendFileDigest(filepath.Join(sourceDir, e.Name()))
		if err != nil {
			return err
		}
		m.Sources[e.Name()] = h
	}
	if len(m.Sources) == 0 {
		return fmt.Errorf("empty snapshot source inventory")
	}
	m.Compiler, err = frontendFileDigest(compiler)
	if err != nil {
		return err
	}
	b, err := os.ReadFile(binary)
	if err != nil {
		return err
	}
	if err = os.WriteFile(filepath.Join(stage, "frontend"), b, 0700); err != nil {
		return err
	}
	m.Binary, err = frontendFileDigest(filepath.Join(stage, "frontend"))
	if err != nil {
		return err
	}
	b, err = json.MarshalIndent(m, "", "  ")
	if err != nil {
		return err
	}
	if err = os.WriteFile(filepath.Join(stage, "manifest.json"), b, 0600); err != nil {
		return err
	}
	if _, err = readFrontendSnapshot(stage, sourceDir, compiler); err != nil {
		return err
	}
	return os.Rename(stage, dir)
}
