// @koichiro
#pragma once
#include <array>
#include <cstddef>
#include <cstdint>
#include <span>
#include <string>

namespace inout_status {
void reset() noexcept;
std::uint64_t calls() noexcept;
std::uint64_t next() noexcept;
void tick() noexcept;

template<class T, class S>
S pointer(T* value, const T& replacement, S code, std::int32_t mode) noexcept {
  tick();
  if (mode != 1) *value = replacement;
  return code;
}
template<class T, class S>
S reference(T& value, const T& replacement, S code, std::int32_t mode) noexcept {
  return pointer(&value, replacement, code, mode);
}
template<class T, class S>
S buffer(T* values, std::size_t count, const T& replacement, S code, std::int32_t mode) noexcept {
  tick();
  if (mode == 0) {
    for (std::size_t i = 0; i < count; ++i) values[i] = replacement;
  } else if (mode != 1 && count != 0) values[0] = replacement;
  return code;
}
template<class T, class S>
S uncounted(T* values, const T& replacement, S code, std::int32_t mode) noexcept {
  return buffer(values, values == nullptr ? 0 : 1, replacement, code, mode);
}
template<class T, std::size_t N, class S>
S array(std::array<T, N>& values, const T& replacement, S code, std::int32_t mode) noexcept {
  return buffer(values.data(), N, replacement, code, mode);
}
template<class T, std::size_t Extent, class S>
S span(std::span<T, Extent> values, const T& replacement, S code, std::int32_t mode) noexcept {
  return buffer(values.data(), values.size(), replacement, code, mode);
}
std::uint64_t ordered(std::uint64_t code, std::span<std::uint8_t, 3> values,
                      const std::uint8_t* original, std::size_t count) noexcept;
}
