package kir

// Adding noexcept to the target type can discard a throwing non-template
// overload before a competing template specialization is considered. Verify
// that both signatures identify the same declaration.
func cppNativeNoexceptCheck(pointerType, address, selected string) string {
	return "  using kir_signature = " + pointerType + ";\n" +
		"  static_assert(std::is_same_v<\n" +
		"      std::integral_constant<kir_signature, static_cast<kir_signature>(" + selected + ")>,\n" +
		"      std::integral_constant<kir_signature, static_cast<kir_signature>(" + address + ")>>,\n" +
		"      \"native overload must be noexcept without changing the selected declaration\");\n"
}
