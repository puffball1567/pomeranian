// @koichiro file
// @spatial file
// @initcheck file
#pragma once
#include <cstdint>

namespace packet {
inline constexpr bool stable_signature = POME_NATIVE_NOTHROW == 1;

inline std::int64_t addBias(std::int64_t value) noexcept(stable_signature && sizeof(std::int64_t) == 8) {
  return value + 20;
}

inline std::int64_t doubleValue(std::int64_t value) noexcept(noexcept(addBias(value)) && ('(' != ')')) {
  return value * 2;
}

inline std::int64_t optionalThrow(std::int64_t value) noexcept(!stable_signature) {
  return value;
}
}
