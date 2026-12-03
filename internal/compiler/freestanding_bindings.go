package compiler

import (
	"fmt"
	"go/ast"
	"go/types"
)

// Binding keys preserve checked object identity, not just source spelling.
// Parameters are reserved first (including unused ones), then declarations in
// AST order. Keys never include addresses, file paths, or token offsets, so
// encoding is deterministic. Unambiguous existing names retain their encoding.
func freestandingIRBindingNames(info *types.Info, body *ast.BlockStmt, signature *types.Signature) map[*types.Var]string {
	names := map[*types.Var]string{}
	counts := map[string]int{}
	add := func(variable *types.Var) {
		if _, exists := names[variable]; exists {
			return
		}
		name := variable.Name()
		index := counts[name]
		counts[name]++
		if index != 0 {
			name = fmt.Sprintf("%s#%d", name, index)
		}
		names[variable] = name
	}
	if signature != nil {
		for i := 0; i < signature.Params().Len(); i++ {
			add(signature.Params().At(i))
		}
		for i := 0; i < signature.Results().Len(); i++ {
			add(signature.Results().At(i))
		}
	}
	ast.Inspect(body, func(node ast.Node) bool {
		if identifier, ok := node.(*ast.Ident); ok {
			if variable, ok := info.Defs[identifier].(*types.Var); ok {
				add(variable)
			}
		}
		return true
	})
	return names
}

func freestandingIRBindingName(variable *types.Var, names map[*types.Var]string) string {
	if name, ok := names[variable]; ok {
		return name
	}
	return variable.Name()
}
