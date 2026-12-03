// Package ownership validates the explicit P1 ownership contract.
package ownership

import (
	_ "embed"
	"encoding/json"
	"fmt"
	"os"
)

//go:embed p1runtime.nim
var nimRuntime string

//go:embed fixedarena.c.txt
var fixedArenaSource string

// NimRuntime returns the P1 runtime prelude embedded into generated modules.
func NimRuntime() string {
	return nimRuntime
}

// FixedArenaSource returns the C allocator linked into strict native builds.
func FixedArenaSource() string {
	return fixedArenaSource
}

type Policy string

const (
	Owned    Policy = "owned"
	Weak     Policy = "weak"
	Borrow   Policy = "borrow"
	Transfer Policy = "transfer"
	Copy     Policy = "copy"
)

type Manifest struct {
	Version   int                     `json:"version"`
	Profile   string                  `json:"profile"`
	Types     map[string]TypeRule     `json:"types"`
	Functions map[string]FunctionRule `json:"functions"`
}

type TypeRule struct {
	Fields map[string]Policy `json:"fields"`
	Export *TypeExportRule   `json:"export,omitempty"`
}

type TypeExportRule struct {
	Release string `json:"release"`
}

type FunctionRule struct {
	Receiver Policy            `json:"receiver,omitempty"`
	Params   map[string]Policy `json:"params,omitempty"`
	Results  []Policy          `json:"results,omitempty"`
	Foreign  *ForeignRule      `json:"foreign,omitempty"`
	Export   *ExportRule       `json:"export,omitempty"`
}

type ForeignRule struct {
	Retains []string `json:"retains,omitempty"`
}

type ExportRule struct {
	Name string `json:"name"`
}

func LoadManifest(path string) (Manifest, error) {
	file, err := os.Open(path)
	if err != nil {
		return Manifest{}, err
	}
	defer file.Close()
	decoder := json.NewDecoder(file)
	decoder.DisallowUnknownFields()
	var manifest Manifest
	if err := decoder.Decode(&manifest); err != nil {
		return Manifest{}, fmt.Errorf("decode ownership manifest: %w", err)
	}
	if manifest.Version != 1 {
		return Manifest{}, fmt.Errorf("ownership manifest version must be 1, got %d", manifest.Version)
	}
	if manifest.Profile != "P1" {
		return Manifest{}, fmt.Errorf("ownership manifest profile must be P1, got %q", manifest.Profile)
	}
	return manifest, nil
}
