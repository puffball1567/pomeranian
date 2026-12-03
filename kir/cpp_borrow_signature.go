package kir

// Match the native call after source arrays expand into pointer/count pairs.
// Callers validate the borrow profile (including the permutation) first. Scalar
// arguments remain values; the sole native pointer is the annotated borrow.
func cppBorrowNativeTypes(f Function) []string {
	var types []string
	for i, p := range f.Parameters {
		if f.ForeignCPP.ParameterPassing[i] == "const-buffer" {
			bufferTypes, _ := cppForeignConstBuffer(p.Type, "")
			types = append(types, bufferTypes...)
		} else {
			types = append(types, cppType(p.Type))
		}
	}
	ordered, _ := cppForeignArgumentOrder(f.ForeignCPP.NativeArgumentOrder, types, types)
	return ordered
}
