package cppfrontendtest

// The native model observes IEEE bit patterns and compares NaNs by class.
// The build uses -ffp-contract=off for the source's separate operations.
const floatingPointReference = `
#include <array>
#include <bit>
#include <cmath>
#include <cstdint>

static std::uint64_t Bits64(double value) {
  return std::isnan(value) ? UINT64_C(0x7ff8000000000000) : std::bit_cast<std::uint64_t>(value);
}

static std::uint32_t Bits32(float value) {
  return std::isnan(value) ? UINT32_C(0x7fc00000) : std::bit_cast<std::uint32_t>(value);
}

template<class T>
static T Arithmetic(T left, T right) {
  const T sum = left + right;
  const T difference = left - right;
  const T product = sum * difference;
  return product / right;
}

static std::array<std::uint64_t, 12> FloatingReference(
    double a, double b, float c, float d, std::int64_t s, std::uint64_t n) {
  const bool ordered = !std::isnan(a);
  const std::array flags{a == b, a != b, a < b, a <= b, a > b, a >= b,
                         ordered, !ordered, false, ordered, false, ordered};
  std::uint64_t mask = 0;
  std::uint64_t bit = 1;
  for (bool flag : flags) {
    if (flag) mask |= bit;
    bit <<= 1;
  }
  const double shape = (a + 0.125) * 2.0 + 1.25;
  const double literal = static_cast<double>(10.0025f) + 1.0 - 0.5;
  return {
      Bits64(Arithmetic(a, b)),
      Bits32(Arithmetic(c, d)),
      Bits32(static_cast<float>(a)),
      Bits64(static_cast<double>(c)),
      Bits64(static_cast<double>(s) + static_cast<double>(static_cast<float>(s))),
      Bits64(static_cast<double>(n) + static_cast<double>(static_cast<float>(n))),
      Bits64(a * b - 1.0),
      Bits32(c * d - 1.0f),
      mask,
      Bits64(shape),
      Bits64(literal),
      Bits32(0.25f),
  };
}
`
