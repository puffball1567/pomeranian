#pragma once
// @koichiro
#include <cstdint>
namespace complex_order {
inline std::uint64_t trace = 0;
inline void reset() noexcept { trace = 0; }
inline std::int64_t next(std::int64_t digit) noexcept {
  trace = trace * 10 + static_cast<std::uint64_t>(digit);
  return digit;
}
inline std::uint64_t read() noexcept { return trace; }
}
