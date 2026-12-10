package projectconfig

import (
	"fmt"
	"os"
	"path/filepath"
)

const BundleToolsFilename = "pomeranian-tools.json"

// FillToolDefaults reads installation defaults only for tools the caller needs.
// A nil slot preserves any explicit selection for that tool.
func FillToolDefaults(koichiro, cxx *string) (string, error) {
	if koichiro == nil && cxx == nil {
		return "", nil
	}
	executable, err := os.Executable()
	if err != nil {
		return "", err
	}
	return fillToolDefaults(executable, koichiro, cxx)
}

func fillToolDefaults(executable string, koichiro, cxx *string) (string, error) {
	if actual, err := filepath.EvalSymlinks(executable); err == nil {
		executable = actual
	}
	path := filepath.Join(filepath.Dir(executable), BundleToolsFilename)
	config, err := Read(path)
	if err != nil && !os.IsNotExist(err) {
		return "", fmt.Errorf("installed tool settings %s: %w", path, err)
	}
	for _, tool := range []struct {
		destination *string
		configured  *string
		command     string
	}{{koichiro, config.Tools.Koichiro, "koichiro"}, {cxx, config.Tools.CXX, "clang++"}} {
		if tool.destination == nil {
			continue
		}
		*tool.destination = tool.command
		if tool.configured != nil {
			*tool.destination = config.ToolPath(*tool.configured)
		}
	}
	return config.Path, nil
}
