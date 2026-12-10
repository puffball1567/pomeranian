#pragma once
// @koichiro
#include <cstddef>
#include <cstdint>
#include <bit>

// @borrows(input)
// @counted_by(input: count)
inline std::int64_t checked_borrow_sum(const std::int64_t* input, std::size_t count) noexcept {
  std::uint64_t total = 0;
  for (std::size_t i = 0; i < count; ++i) total += static_cast<std::uint64_t>(input[i]);
  return std::bit_cast<std::int64_t>(total);
}

// @koichiro
// @borrows(input)
// @counted_by(input: count)
inline std::int64_t checked_borrow_xor(const std::int64_t* input, std::size_t count) noexcept {
  std::int64_t total = 0;
  for (std::size_t i = 0; i < count; ++i) total ^= input[i];
  return total;
}
