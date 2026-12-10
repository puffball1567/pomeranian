#pragma once
#include <bit>
#include <cstdint>
#include <iostream>
#include <string_view>
#include <type_traits>

namespace optional_test {
template <typename T> void value(T input) noexcept {
  if constexpr (std::is_same_v<T, float>) std::cout << std::bit_cast<std::uint32_t>(input);
  else if constexpr (std::is_same_v<T, double>) std::cout << std::bit_cast<std::uint64_t>(input);
  else std::cout << static_cast<std::uint64_t>(input);
  std::cout << ' ';
}
inline void text(std::string_view input) noexcept {
  constexpr char digits[] = "0123456789abcdef";
  std::cout << 'h';
  for (const unsigned char byte : input)
    std::cout << digits[byte >> 4] << digits[byte & 15];
  std::cout << ' ';
}
}

// @koichiro file-wide ownership checking; no declaration follows this marker.
