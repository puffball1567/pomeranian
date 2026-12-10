// @koichiro
#pragma once
#include <cstdint>
namespace demo {
inline std::uint64_t mix(std::uint64_t x, const std::uint64_t& y) noexcept {
  return (x ^ y) + std::uint64_t{17};
}
}
// @spatial
// @initcheck
