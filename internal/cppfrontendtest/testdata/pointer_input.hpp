#pragma once
#include <cstdint>
#include <cstddef>
namespace pointer_input {
inline std::uint64_t calls = 0;
template<class T> T read(const T* value) noexcept { ++calls; return value ? *value : T(7); }
template<class T> const T* echo(const T* value) noexcept { ++calls; return value; }
template<class T> std::uint64_t sum(const T* value) noexcept {
  ++calls; std::uint64_t result = 0;
  for (std::size_t i = 0; i < 3; ++i) result += static_cast<std::uint64_t>(value[i]);
  return result;
}
template<class T> void out(T* output, const T* value) noexcept { ++calls; *output = value ? *value : T(7); }
inline std::uint64_t large(const std::uint8_t* value) noexcept {
  ++calls; std::uint64_t result = 0;
  for (std::size_t i = 0; i < 4096; ++i) result += value[i];
  return result;
}
inline std::uint64_t empty(const std::uint8_t* value) noexcept { ++calls; return value == nullptr ? 0 : 1; }
inline void reset() noexcept { calls = 0; }
inline std::uint64_t count() noexcept { return calls; }
}
