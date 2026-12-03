package kirbridge

import (
	"fmt"
	"path/filepath"
	"strings"

	"github.com/puffball1567/kinmokusei/internal/ast"
)

// The frontend has already loaded, linked and scope-checked the module graph.
// Keep its declaration identities and linked names; never resolve import names
// again or infer source visibility from backend capitalization/linkage.
func checkLinkedImports(program *ast.Program) error {
	for _, imported := range program.Imports {
		if imported.Go || !strings.HasPrefix(imported.Path, ".") {
			return unsupported(imported, "only checked relative named source imports are connected; Go and package imports remain unsupported")
		}
		if imported.ResolvedPath == "" || len(imported.Names) == 0 || len(imported.NameSpans) != len(imported.Names) {
			return unsupported(imported, "source import requires checked target and named binding metadata")
		}
	}
	return nil
}

// A dependency's similarly named helper is not a program entry. Root selection
// is checked before lowering; paths are not retained in serialized KIR.
func checkRootEntry(program *ast.Program, paths []string, entry string) error {
	roots := make(map[string]bool, len(paths))
	for _, path := range paths {
		absolute, err := filepath.Abs(path)
		if err != nil {
			return err
		}
		roots[filepath.Clean(absolute)] = true
	}
	for _, declaration := range program.Declarations {
		function, err := callableDeclaration(declaration)
		if err != nil || function.Name != entry {
			continue
		}
		absolute, err := filepath.Abs(function.NameSpan.Path)
		if err != nil {
			return err
		}
		if roots[filepath.Clean(absolute)] {
			return nil
		}
	}
	return fmt.Errorf("KIR frontend bridge: entry symbol %q is absent from the requested root modules", entry)
}
