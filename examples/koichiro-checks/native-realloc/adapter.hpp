#pragma once
#include <cstddef>
#include <cstdint>
#include <cstdlib>

// @koichiro
// @borrows(input)
inline std::uint64_t grow(const std::uint64_t* input, std::size_t count) noexcept {
  std::uint64_t initial = 0;
  for (std::size_t i = 0; i < count; ++i) initial += input[i];
  // @mem resize_storage { free: free, owner: storage }
  unsigned char* storage = (unsigned char*)malloc(1);
  if (!storage) return 0;
  *storage = static_cast<unsigned char>(initial % 100);
  unsigned char* grown = (unsigned char*)realloc(storage, 2);
  if (grown) {
    storage = grown;
    *storage = static_cast<unsigned char>(*storage + 10);
  }
  const std::uint64_t result = *storage;
  free(storage);
  return result;
}
