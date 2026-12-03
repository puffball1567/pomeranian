package emitcli

import (
	"go-to-nim/internal/cppbindings"
	"go-to-nim/internal/nativebuild"
	"os"
	"path/filepath"
)

func inputs(o nativebuild.Options) ([]string, error) {
	self, _ := os.Executable()
	paths := append([]string{o.Source.SourceFile, o.Source.CPPBindings, o.Source.Frontend, o.Kenbi, o.CXX, self}, o.ProtectedInputs...)
	if o.Source.CPPBindings == "" {
		return paths, nil
	}
	f, err := os.Open(o.Source.CPPBindings)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	catalog, err := cppbindings.Decode(f)
	if err != nil {
		return nil, err
	}
	roots := append([]string{filepath.Dir(o.Source.CPPBindings)}, o.IncludeDirs...)
	for _, header := range catalog.Headers() {
		for _, root := range roots {
			paths = append(paths, filepath.Join(root, filepath.FromSlash(header)))
		}
	}
	return paths, nil
}
