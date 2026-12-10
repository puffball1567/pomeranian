package cppfrontendtest

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
)

// Explicit, task-local reuse is only for ordinary builds. TestMain still runs
// its current-source Koichiro gate; instrumented builds never use this snapshot.
// Fingerprints check recency/integrity, not artifact authenticity or build proof.
type frontendSnapshot struct {
	Version  int               `json:"version"`
	Binary   string            `json:"binarySHA256"`
	Compiler string            `json:"compilerSHA256"`
	Flags    []string          `json:"flags"`
	Sources  map[string]string `json:"sources"`
}

func frontendBaseFlags() []string {
	return []string{"-std=c++20", "-Wall", "-Wextra", "-Werror", "-O1", "-gdwarf-4"}
}

func frontendFileDigest(path string) (string, error) {
	b, err := os.ReadFile(path)
	if err != nil {
		return "", err
	}
	h := sha256.Sum256(b)
	return hex.EncodeToString(h[:]), nil
}

func readFrontendSnapshot(dir, sourceDir, compiler string) (string, error) {
	b, err := os.ReadFile(filepath.Join(dir, "manifest.json"))
	if err != nil {
		return "", err
	}
	var m frontendSnapshot
	if err = json.Unmarshal(b, &m); err != nil {
		return "", err
	}
	expected := frontendBaseFlags()
	if m.Version != 1 || len(m.Flags) != len(expected) {
		return "", fmt.Errorf("unsupported snapshot build profile")
	}
	for i, flag := range expected {
		if m.Flags[i] != flag {
			return "", fmt.Errorf("unsupported snapshot build profile")
		}
	}
	entries, err := os.ReadDir(sourceDir)
	if err != nil {
		return "", err
	}
	n := 0
	for _, e := range entries {
		if e.IsDir() || filepath.Ext(e.Name()) != ".cpp" && filepath.Ext(e.Name()) != ".hpp" {
			continue
		}
		n++
		h, err := frontendFileDigest(filepath.Join(sourceDir, e.Name()))
		if err != nil || m.Sources[e.Name()] != h {
			return "", fmt.Errorf("snapshot source mismatch: %s", e.Name())
		}
	}
	if n == 0 || n != len(m.Sources) {
		return "", fmt.Errorf("snapshot source inventory mismatch")
	}
	h, err := frontendFileDigest(compiler)
	if err != nil || h != m.Compiler {
		return "", fmt.Errorf("snapshot compiler mismatch")
	}
	binary := filepath.Join(dir, "frontend")
	h, err = frontendFileDigest(binary)
	if err != nil || h != m.Binary {
		return "", fmt.Errorf("snapshot binary mismatch")
	}
	info, err := os.Stat(binary)
	if err != nil || runtime.GOOS != "windows" && info.Mode()&0111 == 0 {
		return "", fmt.Errorf("snapshot binary is not executable")
	}
	return binary, nil
}
