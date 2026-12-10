#pragma once
#include <cstddef>
#include <cstdint>

// @koichiro
// @borrows(input)
inline const std::uint64_t* select_buffer(std::uint64_t index,
                                          const std::uint64_t* input,
                                          std::size_t count) noexcept {
  if (index < count) return &input[index];
  if (count != 0 && index == count) return input + count;
  return nullptr;
}
