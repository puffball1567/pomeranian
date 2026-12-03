package kir

// Resolve nearest-even rounding in the integer domain before an exact floating
// conversion. This avoids an intermediate binary64 rounding for binary32.
const cppIntegerFloatPrelude = `
template <typename To, typename From> static inline To kir_integer_float(From value) noexcept {
  bool negative = false;
  if constexpr (std::is_signed_v<From>) negative = value < 0;
  std::uint64_t magnitude = static_cast<std::uint64_t>(value);
  if (negative) magnitude = std::uint64_t{0} - magnitude;
  constexpr unsigned precision = std::numeric_limits<To>::digits;
  const auto width = std::bit_width(magnitude);
  unsigned shift = 0;
  if (width > precision) shift = static_cast<unsigned>(width - precision);
  std::uint64_t significand = magnitude >> shift;
  if (shift != 0) {
    const auto remainder = magnitude & ((std::uint64_t{1} << shift) - 1);
    const auto halfway = std::uint64_t{1} << (shift - 1);
    if (remainder > halfway || (remainder == halfway && (significand & 1) != 0)) ++significand;
  }
  // The significand (including a rounding carry) and power-of-two scaling
  // are exactly representable. Fixed-width integer inputs cannot overflow.
  const To positive = std::ldexp(static_cast<To>(significand), static_cast<int>(shift));
  return negative ? -positive : positive;
}

`
