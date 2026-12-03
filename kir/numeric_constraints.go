package kir

func numericParameterConstraint(constraint string) bool {
	return constraint == "number" || constraint == "floating"
}

// Floating overloads preserve operation-by-operation rounding. The original
// integer helpers still provide defined wrapping and signed division rules.
const cppNumericConstraintPrelude = `
template <typename T> concept kir_number = kir_integer<T> || kir_floating<T>;
template <kir_floating T> static inline T kir_add(T a, T b) noexcept { return kir_float_add(a, b); }
template <kir_floating T> static inline T kir_sub(T a, T b) noexcept { return kir_float_sub(a, b); }
template <kir_floating T> static inline T kir_mul(T a, T b) noexcept { return kir_float_mul(a, b); }
template <kir_floating T> static inline T kir_div(T a, T b) noexcept { return kir_float_div(a, b); }
template <kir_floating T> static inline T kir_neg(T value) noexcept { return -value; }
`
