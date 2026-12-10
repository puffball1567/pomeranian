// @koichiro
#include "out_result.hpp"
namespace out_test {
void zero(std::uint64_t* output) noexcept { (void)output; }
void partial(std::uint64_t value, std::uint64_t* output, std::size_t count) noexcept {
  if (count != 0) output[count - 1] = value;
}
void mix(const std::uint8_t* input, std::size_t count, std::uint8_t* output, std::size_t capacity) noexcept {
  for (std::size_t i = 0; i < count && i < capacity; ++i) output[i] = input[count - 1 - i];
}
// Explicitly instantiate every tested width for the native verification input.
#define KIR_OUT_INSTANTIATE(T) \
  template void value<T>(T, T*) noexcept; \
  template void buffer<T>(T, T*, std::size_t) noexcept;
KIR_OUT_INSTANTIATE(std::int8_t)
KIR_OUT_INSTANTIATE(std::int16_t)
KIR_OUT_INSTANTIATE(std::int32_t)
KIR_OUT_INSTANTIATE(std::int64_t)
KIR_OUT_INSTANTIATE(std::uint8_t)
KIR_OUT_INSTANTIATE(std::uint16_t)
KIR_OUT_INSTANTIATE(std::uint32_t)
KIR_OUT_INSTANTIATE(std::uint64_t)
#undef KIR_OUT_INSTANTIATE
}
