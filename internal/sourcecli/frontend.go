package sourcecli

import (
	"os"
	"path/filepath"
	"runtime"
)

// DefaultFrontend selects only the checked frontend beside the running driver.
func DefaultFrontend() string {
	executable, err := os.Executable()
	if err != nil {
		return ""
	}
	return bundledFrontend(executable)
}

// Only the frontend shipped beside this driver is selected implicitly. PATH
// lookup cannot establish that an unrelated frontend belongs to this bundle.
func bundledFrontend(executable string) string {
	if actual, err := filepath.EvalSymlinks(executable); err == nil {
		executable = actual
	}
	name := "pomeranian-frontend"
	if runtime.GOOS == "windows" {
		name += ".exe"
	}
	path := filepath.Join(filepath.Dir(executable), name)
	info, err := os.Stat(path)
	if err != nil || !info.Mode().IsRegular() || runtime.GOOS != "windows" && info.Mode()&0111 == 0 {
		return ""
	}
	return path
}
