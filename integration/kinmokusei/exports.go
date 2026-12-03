package kirbridge

import (
	"fmt"

	"github.com/puffball1567/kinmokusei/internal/ast"
	"github.com/puffball1567/kinmokusei/internal/source"
)

// Source export visibility is resolved before lowering. Validate the checked
// public-name -> local-declaration mapping, but do not resolve source names a
// second time or confuse visibility with KIR ExportC/target linkage. This path
// emits one closed program; it does not emit a separate public library API.
func checkLinkedExports(program *ast.Program) error {
	if len(program.Exports) == 0 {
		return nil // Legacy visibility remains owned by the frontend.
	}
	locals := map[identity]string{}
	for _, declaration := range program.Declarations {
		name, span := ast.DeclarationBinding(declaration)
		if name != "" {
			locals[key(span)] = name
		}
	}
	type publicName struct{ path, name string }
	seenNames := map[publicName]bool{}
	seenBindings := map[identity]bool{}
	for _, exported := range program.Exports {
		if exported.Span.Path == "" || exported.Inline && len(exported.Names) != 1 {
			return exportMetadataError(exported.Span, "export directive lacks checked file/declaration metadata")
		}
		// An empty non-inline export list is meaningful: that file exports
		// nothing. The frontend has already rejected external private access.
		for _, selected := range exported.Names {
			id := key(selected.ResolvedDeclaration)
			name, exists := locals[id]
			if selected.Name == "" || selected.NameSpan.Path != exported.Span.Path || id.path != exported.Span.Path || !exists {
				return exportMetadataError(selected.NameSpan, "source export requires a checked local top-level declaration identity")
			}
			linked := selected.ResolvedName
			if linked == "" {
				linked = selected.Name // Unrenamed root bindings use the source name.
			}
			if linked != name {
				return exportMetadataError(selected.NameSpan, "source export linked name does not match its checked declaration")
			}
			public := publicName{exported.Span.Path, selected.Name}
			if seenNames[public] || seenBindings[id] {
				return exportMetadataError(selected.NameSpan, "duplicate checked source export")
			}
			seenNames[public], seenBindings[id] = true, true
		}
	}
	return nil
}

func exportMetadataError(span source.Span, detail string) error {
	return fmt.Errorf("%s:%d:%d: KIR frontend bridge: %s", span.Path, span.Start.Line, span.Start.Column, detail)
}
