package kir

import (
	"encoding/json"
	"fmt"
	"path/filepath"
	"slices"
)

// CPPCountedBy describes the two parameters of a verified native buffer.
type CPPCountedBy struct {
	Pointer string `json:"pointer"`
	Count   string `json:"count"`
}

func hasCPPCountedBy(functions []Function) bool {
	return slices.ContainsFunc(functions, func(f Function) bool { return f.CPPCountedBy != nil })
}

func validateCPPCountedByScope(data []byte, path string) error {
	return validateCPPNativeAxis(data, path, "@counted_by", "bounds")
}

func validateCPPNativeAxis(data []byte, path, directive, axis string) error {
	var r struct {
		Scope []struct {
			File      string
			Functions int
			Axes      map[string]struct {
				Mode      string
				Checked   int
				Unchecked []string
			}
		}
	}
	if err := json.Unmarshal(data, &r); err != nil {
		return fmt.Errorf("invalid Koichiro %s scope: %w", axis, err)
	}
	if len(r.Scope) == 1 {
		file := r.Scope[0]
		check := file.Axes[axis]
		if filepath.Clean(file.File) == path && file.Functions > 0 && check.Mode == "file" &&
			check.Checked == file.Functions && len(check.Unchecked) == 0 {
			return nil
		}
	}
	return fmt.Errorf("%s requires file-wide Koichiro %s verification of the native adapter", directive, axis)
}
