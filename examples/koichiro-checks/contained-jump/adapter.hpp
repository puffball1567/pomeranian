#pragma once
#include <csetjmp>
#include <cstddef>
#include <cstdint>

inline void recover(std::jmp_buf& target, bool shouldJump) noexcept {
  if (shouldJump) std::longjmp(target, 1);
}

// @koichiro
// @borrows(input)
inline std::uint64_t sum_checked(const std::uint64_t* input, std::size_t count, bool shouldJump) noexcept {
  std::uint64_t total = 0;
  for (std::size_t i = 0; i < count; ++i) total += input[i];
  std::jmp_buf landing;
  if (setjmp(landing)) {
    return total + 10;
  }
  recover(landing, shouldJump);
  return total;
}
