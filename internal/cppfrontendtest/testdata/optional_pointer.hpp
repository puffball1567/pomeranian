#pragma once
#include <cstdint>
#include <cstddef>
namespace optional_pointer {
inline std::uint64_t calls = 0;
template<class T> T* mut(T x, std::int32_t present) noexcept {
  static T values[4095]; ++calls;
  if (present == 0) return nullptr;
  for (std::size_t i = 0; i < 4095; ++i) values[i] = x;
  values[1] = 7; values[2] = 11; return values;
}
template<class T> const T* read(T x, std::int32_t present) noexcept { return mut(x, present); }
inline void reset() noexcept { calls = 0; }
inline std::uint64_t count() noexcept { return calls; }
}
