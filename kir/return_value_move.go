package kir

// Only terminal aggregate construction can consume these private values.
// Restrict the complete expression tree to builders and plain reads: moving a
// local before a callback, projection or unknown operation could change a later
// read. Repeated names retain copies, as do borrowed parameters. The original
// bindings and KIR are left untouched; whole-value returns retain normal NRVO.
func cppReturnValueBindings(e Expression, f Function, bindings map[string]string) map[string]string {
	if e.Op != "record-new" && e.Op != "array-new" {
		return bindings
	}
	uses := map[string]int{}
	types := map[string]Type{}
	var visit func(Expression) bool
	visit = func(value Expression) bool {
		switch value.Op {
		case "variable":
			uses[value.Name]++
			types[value.Name] = value.Type
		case "record-new", "array-new", "string-literal", "constant":
		default:
			return false
		}
		for _, arg := range value.Arguments {
			if !visit(arg) {
				return false
			}
		}
		return true
	}
	if !visit(e) {
		return bindings
	}
	for _, p := range f.Parameters {
		if p.Ownership != OwnershipValue {
			delete(uses, p.Name)
		}
	}
	var result map[string]string
	for name, count := range uses {
		typ := types[name]
		if count != 1 || isMoveOnly(typ) || !cppHeapStorageValue(typ) {
			continue
		}
		if result == nil {
			result = copyNames(bindings)
		}
		result[name] = "std::move(" + bindings[name] + ")"
	}
	if result == nil {
		return bindings
	}
	return result
}

// Detect heap storage in the copyable portions of a value. Move-only arrays
// have their own lowering and do not require this optimization.
func cppHeapStorageValue(typ Type) bool {
	if typ == TypeString || isMap(typ) || (isDynamicArray(typ) && !isOwnedArray(typ)) {
		return true
	}
	if n, element, ok := ArrayInfo(typ); ok {
		return n != 0 && cppHeapStorageValue(element)
	}
	if fields, ok := RecordInfo(typ); ok {
		for _, field := range fields {
			if cppHeapStorageValue(field.Type) {
				return true
			}
		}
	}
	return false
}
