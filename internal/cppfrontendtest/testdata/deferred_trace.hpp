#pragma once
// @koichiro
#include <cstdint>
#include <bit>
namespace deferred_fixture {
inline std::uint64_t hash = 0;
inline std::uint64_t count = 0;
inline void record(std::int64_t value) noexcept {
  hash = hash * UINT64_C(131) + static_cast<std::uint64_t>(value);
  ++count;
}
inline void pair(std::int64_t value, bool flag) noexcept {
  record(value); record(flag ? 901 : 900);
}
inline void empty() noexcept { record(313); }
inline std::int64_t next(std::int64_t value) noexcept {
  const auto bits = static_cast<std::uint64_t>(value);
  record(std::bit_cast<std::int64_t>(bits + UINT64_C(100)));
  return std::bit_cast<std::int64_t>(bits + UINT64_C(1));
}
}
