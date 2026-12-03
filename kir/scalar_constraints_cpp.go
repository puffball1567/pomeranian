package kir

type cppConstraintUse struct {
	integer    bool
	numeric    bool
	ordered    bool
	comparable bool
}

func cppConstraintsForModule(module Module) cppConstraintUse {
	var uses cppConstraintUse
	for _, function := range module.Functions {
		for _, parameter := range function.TypeParameters {
			switch parameter.Constraint {
			case "integer", "signedInteger", "unsignedInteger":
				uses.integer = true
			case "number", "floating":
				uses.numeric = true
			case "ordered":
				uses.ordered = true
			case "comparable":
				uses.comparable = true
			}
		}
	}
	return uses
}

// KIR integer types map to the exact-width native aliases. The standard
// integral concepts also accept bool and C++ character types.
const cppScalarConstraintPrelude = `
template<class T> concept kir_signed_integer =
  std::is_same_v<T, std::int8_t> || std::is_same_v<T, std::int16_t> ||
  std::is_same_v<T, std::int32_t> || std::is_same_v<T, std::int64_t>;
template<class T> concept kir_unsigned_integer =
  std::is_same_v<T, std::uint8_t> || std::is_same_v<T, std::uint16_t> ||
  std::is_same_v<T, std::uint32_t> || std::is_same_v<T, std::uint64_t>;
template<class T> concept kir_integer = kir_signed_integer<T> || kir_unsigned_integer<T>;
template<class T> concept kir_floating = std::is_same_v<T, float> || std::is_same_v<T, double>;
`
