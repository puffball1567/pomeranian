package kir

// A string buffer lends the wrapper's byte sequence without NUL termination
// semantics. Empty strings use the same null/zero convention as scalar buffers.
func cppForeignStringBuffer(argument string) ([]string, []string) {
	return []string{"const char*", "std::size_t"},
		[]string{argument + ".empty() ? nullptr : " + argument + ".data()", argument + ".size()"}
}
