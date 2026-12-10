package nativebuild

import (
	"debug/elf"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

func validateArtifact(path string, object bool) error {
	info, err := os.Lstat(path)
	if err != nil || !info.Mode().IsRegular() || info.Size() == 0 || (info.Mode()&0111 == 0) != object {
		return fmt.Errorf("native compiler did not produce a regular artifact with the expected mode")
	}
	f, err := elf.Open(path)
	if err != nil {
		return fmt.Errorf("native output is not ELF: %w", err)
	}
	defer f.Close()
	if f.Class != elf.ELFCLASS64 || f.Data != elf.ELFDATA2LSB || f.Machine != elf.EM_X86_64 {
		return fmt.Errorf("native output does not match the Linux x86_64 ELF profile")
	}
	if object && f.Type != elf.ET_REL {
		return fmt.Errorf("native output is not a relocatable object")
	}
	if !object && ((f.Type != elf.ET_EXEC && f.Type != elf.ET_DYN) || f.Entry == 0) {
		return fmt.Errorf("native output is not an executable")
	}
	return nil
}

// An existing executable can be replaced only after a successful complete
// build. Inputs, symlinks, nonexecutables and special files are never replaced.
func (o Options) checkOutput() error {
	// Protect source paths, including modules other than the entry file.
	switch strings.ToLower(filepath.Ext(o.Output)) {
	case ".pome", ".kirsrc", ".km", ".cpp", ".c", ".hpp", ".h", ".go", ".json":
		return fmt.Errorf("native output cannot replace a source/catalog file")
	}
	info, err := os.Lstat(o.Output)
	if os.IsNotExist(err) {
		return nil
	}
	if err != nil {
		return err
	}
	if o.Object {
		if err := validateArtifact(o.Output, true); err != nil {
			return fmt.Errorf("refusing to replace output with an object: %w", err)
		}
	} else if !info.Mode().IsRegular() || info.Mode()&0111 == 0 {
		return fmt.Errorf("refusing to replace output that is not a regular executable")
	}
	self, _ := os.Executable()
	inputs := append([]string{o.Source.SourceFile, o.Source.CPPBindings, o.Source.MMIOMap, o.Source.Frontend, o.Koichiro, o.CXX, self}, o.ProtectedInputs...)
	inputs = append(inputs, o.Source.AutomaticHeaderInputs()...)
	for _, path := range inputs {
		if path == "" {
			continue
		}
		input, err := os.Stat(path)
		if err == nil && os.SameFile(info, input) {
			return fmt.Errorf("native output aliases a build input/tool")
		}
	}
	return nil
}
