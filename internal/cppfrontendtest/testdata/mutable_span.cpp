// @koichiro
#include "mutable_span.hpp"

namespace mutable_span {
static std::uint64_t counter = 0;
void reset() noexcept { counter = 0; }
std::uint64_t calls() noexcept { return counter; }
std::uint64_t next() noexcept { return ++counter; }
void tick() noexcept { ++counter; }
void ordered(std::uint64_t bias, std::span<std::uint8_t, 3> values,
             const std::uint8_t* input, std::size_t count) noexcept {
  tick();
  if (count == 0) return;
  values[0] = static_cast<std::uint8_t>(input[0] + bias);
  values[2] = input[0];
}
}
