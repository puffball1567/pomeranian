package kir

import "go-to-nim/internal/koichirochecks"

const cppPrelude = `// Code generated from KIR. DO NOT EDIT.
#include <bit>
#include <climits>
#include <cstddef>
#include <cstdint>
#include <limits>
#include <type_traits>
#include <utility>

static_assert(CHAR_BIT == 8, "KIR requires 8-bit bytes");

template <typename T>
using kir_unsigned_t = std::make_unsigned_t<T>;

// Keep arithmetic unsigned even when uint8_t/uint16_t would promote to int.
template <typename T>
using kir_work_t = std::common_type_t<unsigned, kir_unsigned_t<T>>;

// @invalidates()
template <typename T>
static constexpr kir_unsigned_t<T> kir_bits(T value) noexcept {
  if constexpr (std::is_signed_v<T>) {
    return std::bit_cast<kir_unsigned_t<T>>(value);
  } else {
    return value;
  }
}

// @invalidates()
template <typename T>
static constexpr T kir_from_bits(kir_unsigned_t<T> value) noexcept {
  if constexpr (std::is_signed_v<T>) {
    return std::bit_cast<T>(value);
  } else {
    return value;
  }
}

// @invalidates()
template <typename To, typename From>
static constexpr To kir_cast(From value) noexcept {
  using U = kir_unsigned_t<To>;
  return kir_from_bits<To>(static_cast<U>(value));
}

template <typename To, typename From> static inline To kir_float_cast(From value) noexcept;

// Integer-only instantiations do not reference the optional floating prelude.
template <typename To, typename From> static inline To kir_numeric_cast(From value) noexcept {
  if constexpr (std::is_integral_v<To>) return kir_cast<To>(value);
  else return kir_float_cast<To>(value);
}

// @invalidates()
template <typename T> static constexpr T kir_add(T a, T b) noexcept { return kir_from_bits<T>(kir_unsigned_t<T>(kir_work_t<T>(kir_bits(a)) + kir_work_t<T>(kir_bits(b)))); }
// @invalidates()
template <typename T> static constexpr T kir_sub(T a, T b) noexcept { return kir_from_bits<T>(kir_unsigned_t<T>(kir_work_t<T>(kir_bits(a)) - kir_work_t<T>(kir_bits(b)))); }
// @invalidates()
template <typename T> static constexpr T kir_mul(T a, T b) noexcept { return kir_from_bits<T>(kir_unsigned_t<T>(kir_work_t<T>(kir_bits(a)) * kir_work_t<T>(kir_bits(b)))); }
// @invalidates()
template <typename T> static constexpr T kir_and(T a, T b) noexcept { return kir_from_bits<T>(kir_unsigned_t<T>(kir_bits(a) & kir_bits(b))); }
// @invalidates()
template <typename T> static constexpr T kir_or(T a, T b) noexcept { return kir_from_bits<T>(kir_unsigned_t<T>(kir_bits(a) | kir_bits(b))); }
// @invalidates()
template <typename T> static constexpr T kir_xor(T a, T b) noexcept { return kir_from_bits<T>(kir_unsigned_t<T>(kir_bits(a) ^ kir_bits(b))); }
// @invalidates()
template <typename T> static constexpr T kir_neg(T value) noexcept { return kir_from_bits<T>(kir_unsigned_t<T>(kir_work_t<T>(0) - kir_work_t<T>(kir_bits(value)))); }
// @invalidates()
template <typename T> static constexpr T kir_not(T value) noexcept { return kir_from_bits<T>(kir_unsigned_t<T>(~kir_bits(value))); }

// @invalidates()
extern "C" void __builtin_trap();
// @invalidates()
` + koichirochecks.TerminalPrimitive + `

// @invalidates()
template <typename T>
static inline T kir_div(T a, T b) noexcept {
  if (b == 0) kir_trap();
  if constexpr (std::is_signed_v<T>) {
    if (a == std::numeric_limits<T>::min() && b == T(-1)) return a;
  }
  return T(a / b);
}

// @invalidates()
template <typename T>
static inline T kir_rem(T a, T b) noexcept {
  if (b == 0) kir_trap();
  if constexpr (std::is_signed_v<T>) {
    if (a == std::numeric_limits<T>::min() && b == T(-1)) return T(0);
  }
  return T(a % b);
}

// @invalidates()
template <typename C>
static inline std::uint64_t kir_shift_count(C count) noexcept {
  if constexpr (std::is_signed_v<C>) {
    if (count < 0) kir_trap();
  }
  return static_cast<std::uint64_t>(count);
}

// @invalidates()
template <typename T, typename C>
static inline T kir_shl(T value, C raw_count) noexcept {
  const std::uint64_t count = kir_shift_count(raw_count);
  constexpr std::uint64_t width = sizeof(T) * CHAR_BIT;
  if (count >= width) return T(0);
  return kir_from_bits<T>(kir_unsigned_t<T>(kir_work_t<T>(kir_bits(value)) << count));
}

// @invalidates()
template <typename T, typename C>
static inline T kir_shr(T value, C raw_count) noexcept {
  const std::uint64_t count = kir_shift_count(raw_count);
  constexpr std::uint64_t width = sizeof(T) * CHAR_BIT;
  const auto bits = kir_bits(value);
  if (count >= width) {
    if constexpr (std::is_signed_v<T>) return value < 0 ? T(-1) : T(0);
    return T(0);
  }
  if constexpr (std::is_signed_v<T>) {
    if (value < 0 && count != 0) {
      const auto fill = kir_unsigned_t<T>(~kir_work_t<T>(0) << (width - count));
      return kir_from_bits<T>(kir_unsigned_t<T>((bits >> count) | fill));
    }
  }
  return kir_from_bits<T>(kir_unsigned_t<T>(bits >> count));
}

`
