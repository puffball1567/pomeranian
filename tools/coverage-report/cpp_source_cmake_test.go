package main

import (
	"os"
	"path/filepath"
	"regexp"
	"testing"
)

// The glob-based verification build and the distributed CMake target must
// include the same translation units when implementation files are split.
func TestCPPSourceCMakeManifest(t *testing.T) {
	root, err := moduleRoot()
	if err != nil {
		t.Fatal(err)
	}
	dir := filepath.Join(root, "frontend", "cpp")
	data, err := os.ReadFile(filepath.Join(dir, "CMakeLists.txt"))
	if err != nil {
		t.Fatal(err)
	}
	listed := map[string]int{}
	for _, name := range regexp.MustCompile(`\b[A-Za-z_][A-Za-z_0-9]*\.cpp\b`).FindAllString(string(data), -1) {
		listed[name]++
	}
	files, err := filepath.Glob(filepath.Join(dir, "*.cpp"))
	if err != nil || len(files) == 0 {
		t.Fatalf("implementation inventory: %v", err)
	}
	for _, file := range files {
		name := filepath.Base(file)
		if listed[name] != 1 {
			t.Errorf("CMake must list %s exactly once, got %d", name, listed[name])
		}
		delete(listed, name)
	}
	if len(listed) != 0 {
		t.Errorf("CMake lists nonexistent translation units: %v", listed)
	}
}
