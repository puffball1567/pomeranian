#pragma once
#include <cstddef>
#include <cstdint>
#include <cstdlib>

// @borrows(input)
inline std::uint64_t sum_release(const std::uint64_t* input, std::size_t count) noexcept {
  std::uint64_t total = 0;
  for (std::size_t i = 0; i < count; ++i) total += input[i];
  // @mem reviewed_byte { free: free, owner: storage }
  unsigned char* storage = (unsigned char*)malloc(1);
  if (!storage) return 0;
  *storage = static_cast<unsigned char>(total % 100);
  const std::uint64_t result = *storage;
  free(storage);
  return result;
}
