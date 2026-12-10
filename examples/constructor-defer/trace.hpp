#pragma once
// @koichiro
#include <cstdint>
namespace constructor_defer_example {
inline std::uint64_t trace = 0;
inline void record(std::uint64_t value) noexcept { trace = trace * 10 + value; }
inline std::uint64_t read() noexcept { return trace; }
}
// @koichiro
// @spatial
// @initcheck
