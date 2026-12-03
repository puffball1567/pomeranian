#pragma once
#include <cstdint>
#include <cstddef>
namespace out_status {
template<class T> std::int32_t value(T input, std::int32_t mode, T* output) noexcept {
  if (mode != 1) *output = input;
  return mode == 1 ? -17 : (mode == 2 ? 29 : 0);
}
template<class T> std::int32_t buffer(T input, std::int32_t mode, T* output, std::size_t capacity) noexcept {
  if (mode == 0) { for (std::size_t i = 0; i < capacity; ++i) output[i] = input; }
  if (mode == 2 && capacity != 0) output[capacity - 1] = input;
  return mode == 1 ? -17 : (mode == 2 ? 29 : 0);
}
template<class S> S code(S status, std::uint64_t* output) noexcept { *output = 7; return status; }
}
