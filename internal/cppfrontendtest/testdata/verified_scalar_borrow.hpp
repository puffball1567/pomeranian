#pragma once
#include <cstddef>
#include <cstdint>
#include <bit>

// @koichiro
// @borrows(input)
// @counted_by(input: count)
inline std::int64_t checked_borrow_weighted(std::int64_t bias,
                                          const std::int64_t* input,
                                          std::size_t count,
                                          std::int64_t scale,
                                          bool negative) noexcept {
  std::uint64_t total = static_cast<std::uint64_t>(bias);
  for (std::size_t i = 0; i < count; ++i)
    total += static_cast<std::uint64_t>(input[i]) * static_cast<std::uint64_t>(scale);
  if (negative) total = std::uint64_t{0} - total;
  return std::bit_cast<std::int64_t>(total);
}

// @koichiro
// @borrows(input)
// @counted_by(input: count)
inline bool checked_borrow_flags(std::size_t count, bool expected,
                                const bool* input) noexcept {
  bool matches = true;
  for (std::size_t i = 0; i < count; ++i) matches = matches && input[i] == expected;
  return matches;
}
