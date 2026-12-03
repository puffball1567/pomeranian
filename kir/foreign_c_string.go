package kir

// A C string is a call-scoped borrow of an owning wrapper snapshot. Embedded
// NUL is rejected before the native call rather than silently truncating bytes.
func cppForeignCString(argument string) (string, string) {
	return "const char*", argument + ".c_str()"
}

func cppForeignCStringGuard(argument string) string {
	return "  if (" + argument + ".find('\\0') != std::string::npos) kir_trap();\n"
}

func foreignCStringMayTrap(contract *ForeignCPP) bool {
	for _, mode := range contract.ParameterPassing {
		if mode == "c-string" {
			return true
		}
	}
	return false
}
