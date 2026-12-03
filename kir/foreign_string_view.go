package kir

// The explicit size preserves embedded zero bytes and does not scan for a C
// terminator. The view borrows only the wrapper's owning string snapshot.
func cppForeignStringView(argument string) (string, string) {
	return "std::string_view", "std::string_view(" + argument + ".data(), " + argument + ".size())"
}
