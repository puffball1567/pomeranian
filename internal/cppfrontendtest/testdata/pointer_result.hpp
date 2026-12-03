#pragma once
#include <cstdint>
#include <cstddef>
namespace pointer_result {
inline std::uint64_t calls = 0;
template<class T> T* mut(T x) noexcept {
  static T values[4096];
  for (std::size_t i = 0; i < 4096; ++i) values[i] = x;
  values[1] = 7; values[2] = 11; ++calls; return values;
}
template<class T> const T* read(T x) noexcept { return mut(x); }
template<class T> const T* borrow(std::size_t n, const T* input) noexcept {
  return n >= 3 ? input + n - 3 : nullptr;
}
inline std::uint8_t* null_mut() noexcept { return nullptr; }
inline const std::uint8_t* null_const() noexcept { return nullptr; }
inline void reset() noexcept { calls = 0; }
inline std::uint64_t count() noexcept { return calls; }
}
