#pragma once
#include <cstdint>
namespace out_fields {
template<class T> void fields(T input, std::int32_t mode, T* first, std::uint64_t* second) noexcept {
  if (mode == 0) { *first = input; *second = 7; }
  if (mode == 2) *second = 9;
}
template<class T> std::int32_t status(T input, std::int32_t mode, T* first, std::uint64_t* second) noexcept {
  fields(input, mode, first, second);
  return mode == 1 ? -17 : (mode == 2 ? 29 : 0);
}
}
