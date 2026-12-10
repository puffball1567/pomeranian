#pragma once
#include <cstddef>
#include <cstdint>

// @koichiro
// @borrows(input)
inline std::uint64_t accumulate_buffer(std::uint64_t bias,
                                      const std::uint64_t* input,
                                      std::size_t count) noexcept {
  for (std::size_t i = 0; i < count; ++i) bias += input[i];
  return bias;
}
