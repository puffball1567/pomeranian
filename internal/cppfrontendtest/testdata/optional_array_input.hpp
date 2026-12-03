#pragma once
#include <cstdint>
#include <cstddef>
namespace optional_array_input {
inline std::uint64_t calls = 0, trace = 0;
template<class T> std::uint64_t sum(const T* value) noexcept {
  ++calls; if (!value) return 37;
  std::uint64_t result = 1;
  for (std::size_t i = 0; i < 3; ++i) result += static_cast<std::uint64_t>(value[i]);
  return result;
}
template<class T> std::uint64_t counted(const T* value, std::size_t count) noexcept {
  ++calls; if (!value) return count == 0 ? 43 : 999;
  std::uint64_t result = count == 0 ? 17 : 1;
  for (std::size_t i = 0; i < count; ++i) result += static_cast<std::uint64_t>(value[i]);
  return result;
}
template<class T> const T* echo(const T* value) noexcept { ++calls; return value; }
inline std::uint64_t empty(const std::uint8_t* value) noexcept { ++calls; return value ? 17 : 43; }
inline std::uint8_t mark(std::uint8_t value) noexcept { ++calls; trace = trace*10 + value; return value; }
inline void reset() noexcept { calls = 0; trace = 0; }
inline std::uint64_t callCount() noexcept { return calls; }
inline std::uint64_t markTrace() noexcept { return trace; }
}
