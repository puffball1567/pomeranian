#pragma once
#include <cstddef>
#include <cstdint>

// @borrows(left)
// @borrows(right)
inline std::uint64_t combine(const std::uint64_t* left, const std::uint64_t* right) noexcept {
  return *left + *right;
}

// @borrows(input)
inline std::uint64_t sum_distinct(const std::uint64_t* input, std::size_t count) noexcept {
  std::uint64_t total = 0;
  for (std::size_t i = 0; i < count; ++i) total += input[i];
  std::uint64_t bonus = 10;
  return combine(&total, &bonus);
}
