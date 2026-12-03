#pragma once
#include <cstdint>
#include <cstddef>
namespace argument_order {
template<class T>
std::int32_t reorder(std::uint32_t* written, std::size_t ni, const T* input, std::size_t nt, std::uint16_t* tail, T bias, std::size_t nd, T* data) noexcept {
  const auto n = ni < nd ? ni : nd;
  for (std::size_t i = 0; i < n; ++i) data[i] = input[n - 1 - i];
  if (n != 0) data[0] = bias;
  if (nt != 0) tail[nt - 1] = 17;
  *written = static_cast<std::uint32_t>(n);
  return ni > nd ? 29 : 0;
}
template<class T>
std::int32_t ref(std::uint32_t& written, std::size_t ni, const T* input, std::size_t nt, std::uint16_t* tail, T bias, std::size_t nd, T* data) noexcept {
  return reorder(&written, ni, input, nt, tail, bias, nd, data);
}
inline std::uint64_t join(std::uint64_t high, std::uint64_t low) noexcept { return high * 10 + low; }
inline std::uint64_t bytes(std::size_t n, const char* text) noexcept {
  std::uint64_t sum = 0;
  for (std::size_t i = 0; i < n; ++i) sum += static_cast<unsigned char>(text[i]);
  return sum;
}
}
