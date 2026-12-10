// @koichiro
#include "inout_status.hpp"
namespace inout_status {
static std::uint64_t counter;
void reset() noexcept { counter = 0; }
std::uint64_t calls() noexcept { return counter; }
std::uint64_t next() noexcept { return ++counter; }
void tick() noexcept { ++counter; }
std::uint64_t ordered(std::uint64_t code, std::span<std::uint8_t, 3> values,
                      const std::uint8_t* original, std::size_t count) noexcept {
  tick();
  if (count != 0) {
    values[0] = static_cast<std::uint8_t>(original[0] + code);
    values[2] = original[0];
  }
  return code;
}
}
