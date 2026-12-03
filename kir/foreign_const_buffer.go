package kir

// Buffers expand one source array into two adjacent native parameters.
// The count is in elements, never bytes; no caller-supplied length is accepted.
func cppForeignConstBuffer(typ Type, argument string) ([]string, []string) {
	length, element, _ := ArrayInfo(typ)
	pointer := argument + ".data()"
	if length == 0 {
		pointer = "nullptr"
	}
	return []string{"const " + cppType(element) + "*", "std::size_t"}, []string{pointer, argument + ".size()"}
}

func foreignConstBufferType(typ Type) bool {
	_, element, ok := ArrayInfo(typ)
	return ok && isRuntimeType(element)
}
