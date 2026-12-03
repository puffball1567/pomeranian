package kir

// These algorithms snapshot input, callback, captures and seed in separate
// full-expressions. Only recursively copyable types can release all transient
// source borrows at each boundary; an owner or lifetime-bearing Ref cannot be
// hidden in a container, callback signature or unconstrained type parameter.
func stagedArrayAlgorithm(function Function, e Expression) bool {
	switch e.Op {
	case "array-find", "array-findLast", "array-findOr", "array-findLastOr", "array-map", "array-flatMap", "array-reduce", "array-reduceRight", "array-findIndex", "array-findLastIndex", "array-some", "array-every", "array-countIf", "array-forEach", "array-partition", "array-groupBy", "array-distinctBy":
	default:
		return false
	}
	if !scalarLoopValueType(function, e.Type) {
		return false
	}
	for _, a := range e.Arguments {
		if !scalarLoopValueType(function, a.Type) {
			return false
		}
	}
	return true
}
