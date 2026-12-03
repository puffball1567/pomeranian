#pragma once
#include <cstddef>
#include <cstdint>
namespace out_test {
template<class T> void value(T input, T* output) noexcept { *output = input; }
template<class T> void buffer(T input, T* output, std::size_t count) noexcept {
  for (std::size_t i = 0; i < count; ++i) output[i] = input;
}
void zero(std::uint64_t* output) noexcept;
void partial(std::uint64_t value, std::uint64_t* output, std::size_t count) noexcept;
void mix(const std::uint8_t* input, std::size_t count, std::uint8_t* output, std::size_t capacity) noexcept;
}
