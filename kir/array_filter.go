package kir

// Selecting from a fixed input has a runtime-sized result. Require the same copy
// proof as owning storage, including symbolic leaves in nested values. Keep
// this separate from fixed map, whose result retains a compile-time extent.
func fixedArraySelectionElement(function Function, e Expression) (Type, bool) {
	if (e.Op != "array-filter" && !arrayBucketOperation(e.Op)) || len(e.Arguments) == 0 {
		return "", false
	}
	n, element, ok := ArrayInfo(e.Arguments[0].Type)
	return element, ok && n <= 4096 && isDynamicArray(DynamicArrayType(element)) && scalarLoopValueType(function, element)
}
