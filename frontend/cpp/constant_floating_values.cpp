// @koichiro
#include "constant_floating_values.hpp"
#include "constant_integer.hpp"
#include "floating_point.hpp"
#include <bit>
#include <cfenv>
#include <charconv>
#include <cmath>
#include <limits>
#include <type_traits>

namespace source_frontend::constant_floating {
static_assert(sizeof(float) == 4 && sizeof(double) == 8 &&
    std::numeric_limits<float>::is_iec559 && std::numeric_limits<double>::is_iec559 &&
    std::numeric_limits<float>::digits == 24 && std::numeric_limits<double>::digits == 53);
#if defined(__FAST_MATH__) || (defined(__FINITE_MATH_ONLY__) && __FINITE_MATH_ONLY__ > 0)
#error "Floating constant evaluation requires the ordinary IEEE floating profile"
#endif
std::uint64_t integer_bits(const Expression& value) {
  const bool negative = !value.text.empty() && value.text.front() == '-';
  const auto* start = value.text.data() + (negative ? 1 : 0);
  std::uint64_t bits = 0;
  const auto parsed = std::from_chars(start, value.text.data() + value.text.size(), bits);
  if (parsed.ec != std::errc{} || parsed.ptr != value.text.data() + value.text.size())
    throw std::runtime_error("floating constant requires a canonical integer representation");
  return (negative ? std::uint64_t{0} - bits : bits) & constant_integer::mask(value.type);
}
void require_environment() {
  if (std::fegetround() != FE_TONEAREST)
    throw std::runtime_error("floating constants require round-to-nearest evaluation");
  volatile float small32 = std::bit_cast<float>(std::uint32_t{1});
  volatile double small64 = std::bit_cast<double>(std::uint64_t{1});
  volatile float one32 = 1.0f;
  volatile double one64 = 1.0;
  volatile float result32 = small32 * one32;
  volatile double result64 = small64 * one64;
  if (std::bit_cast<std::uint32_t>(float(result32)) != 1 ||
      std::bit_cast<std::uint64_t>(double(result64)) != 1)
    throw std::runtime_error("floating constants require gradual underflow");
}
template<class T> T read(const Expression& value) {
  using U = std::conditional_t<sizeof(T) == 4, std::uint32_t, std::uint64_t>;
  if (value.kind != "bit-cast" || value.arguments.size() != 1 || !floating_type(value.type))
    throw std::runtime_error("floating constant requires a folded representation");
  return std::bit_cast<T>(static_cast<U>(integer_bits(value.arguments.at(0))));
}
template<class T> Expression store(T value) {
  using U = std::conditional_t<sizeof(T) == 4, std::uint32_t, std::uint64_t>;
  const auto type = sizeof(T) == 4 ? "f32" : "f64";
  return Expression{"bit-cast", type,
      {Expression{"literal", std::to_string(std::bit_cast<U>(value)), {}, sizeof(T) == 4 ? "u32" : "u64"}}, type};
}
template<class T> T from_integer(const Expression& value) {
  const auto bits = integer_bits(value);
  const bool negative = constant_integer::negative(bits, value.type);
  auto magnitude = negative ? (std::uint64_t{0} - bits) & constant_integer::mask(value.type) : bits;
  const auto width = std::bit_width(magnitude);
  constexpr unsigned precision = std::numeric_limits<T>::digits;
  const unsigned shift = width > precision ? static_cast<unsigned>(width - precision) : 0;
  auto significand = magnitude >> shift;
  if (shift != 0) {
    const auto remainder = magnitude & ((std::uint64_t{1} << shift) - 1);
    const auto halfway = std::uint64_t{1} << (shift - 1);
    if (remainder > halfway || (remainder == halfway && (significand & 1) != 0)) ++significand;
  }
  const T positive = std::ldexp(static_cast<T>(significand), static_cast<int>(shift));
  return negative ? -positive : positive;
}
template<class T> T converted(const Expression& value) {
  if (integer_type(value.type)) return from_integer<T>(value);
  if (value.type == "f32") return static_cast<T>(read<float>(value));
  const double source = read<double>(value);
  if constexpr (sizeof(T) == 4) {
    if (std::isnan(source)) return std::numeric_limits<float>::quiet_NaN();
    constexpr double maximum = 0x1.fffffep127, overflow = 0x1.ffffffp127;
    if (source > maximum) return source < overflow ? std::numeric_limits<float>::max() : std::numeric_limits<float>::infinity();
    if (source < -maximum) return source > -overflow ? -std::numeric_limits<float>::max() : -std::numeric_limits<float>::infinity();
  }
  volatile T result = static_cast<T>(source);
  return result;
}
template float read<float>(const Expression&);
template double read<double>(const Expression&);
template Expression store<float>(float);
template Expression store<double>(double);
template float converted<float>(const Expression&);
template double converted<double>(const Expression&);
}
// @koichiro file-wide ownership checking; no declaration follows this marker.
// @spatial
// @initcheck
