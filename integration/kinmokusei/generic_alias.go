package kirbridge

import "github.com/puffball1567/kinmokusei/internal/ast"

const maxAliasExpansionDepth = 128

// The frontend supplies an identity-checked, substituted TypeRef. Do not
// substitute parameter names again: alias parameters may shadow the caller's
// parameters, and doing so would rebind a type to the wrong declaration.
func (a *adapter) checkedAliasExpansion(ref ast.TypeRef) (ast.TypeRef, error) {
	decl, ok := a.aliases[key(ref.ResolvedDeclaration)]
	if !ok || !decl.Alias || !ref.NativeNamed || len(decl.TypeParameters) == 0 || len(ref.GenericArguments) != len(decl.TypeParameters) || ref.LoweredType == nil {
		return ast.TypeRef{}, unsupported(ref, "generic alias requires checked declaration, arity and expanded type metadata")
	}
	if ref.Qualifier != "" || ref.Element != nil || ref.Pointee != nil || ref.Return != nil || ref.Object || ref.Struct || ref.Interface || ref.GoStruct || ref.Go {
		return ast.TypeRef{}, unsupported(ref, "generic alias metadata contains an unsupported outer type shape")
	}
	if a.aliasDepth >= maxAliasExpansionDepth {
		return ast.TypeRef{}, unsupported(ref, "generic alias expansion depth limit (128) exceeded")
	}
	return *ref.LoweredType, nil
}
