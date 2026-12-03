package kir

// A snapshot owns its recursive value storage. Shape acceptance and the
// enclosing function's universal copy proof are separate requirements.
func deferredSnapshotType(t Type, depth int) bool {
	return functionDeferredSnapshotType(Function{}, t, depth)
}

func functionDeferredSnapshotType(f Function, t Type, depth int) bool {
	return deferredSnapshotShape(t, depth) && genericCopyValueType(f, t)
}

func deferredSnapshotShape(t Type, depth int) bool {
	if depth > 32 {
		return false
	}
	if isComplex(t) {
		return true
	}
	if element, ok := storageArrayElement(t); ok {
		return deferredSnapshotShape(element, depth+1)
	}
	if fields, ok := storageRecordFields(t); ok {
		for _, field := range fields {
			if !deferredSnapshotShape(field.Type, depth+1) {
				return false
			}
		}
		return true
	}
	if parameters, result, ok := storageFunctionShape(t); ok {
		for _, parameter := range parameters {
			if !deferredSnapshotShape(parameter, depth+1) {
				return false
			}
		}
		return result == TypeVoid || deferredSnapshotShape(result, depth+1)
	}
	return dynamicArrayValueElement(t, depth)
}
