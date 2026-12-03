package kir

// Generic value slots may be specialized only with closed copyable types.
// Resource slots retain their concrete declared identity and inferred mode;
// this does not specialize a type parameter into an owner or a lifetime.
func cppStableOwnerInstantiation(e Expression, f Function) bool {
	if len(e.TypeArguments) != len(f.TypeParameters) {
		return false
	}
	for _, typ := range e.TypeArguments {
		if !genericFunctionValueArgument(typ) {
			return false
		}
	}
	for i, argument := range e.Arguments {
		if stableOwnerArgumentType(argument.Type) &&
			(f.Parameters[i].Type != argument.Type || !validFunctionType(f.Parameters[i].Type, nil)) {
			return false
		}
	}
	return true
}
