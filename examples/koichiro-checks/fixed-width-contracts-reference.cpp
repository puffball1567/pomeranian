// @koichiro
#include <cstdint>
#include <cstdio>
#include <limits>

static std::int16_t choose(std::int16_t start, std::int16_t end, std::int16_t candidate) noexcept {
  return candidate < end ? candidate : start;
}

int main() {
  const auto smallest16 = std::numeric_limits<std::int16_t>::min();
  const auto smallest32 = std::numeric_limits<std::int32_t>::min();
  const auto largest32 = std::numeric_limits<std::uint32_t>::max();
  const std::int8_t result8 = -1;
  const std::int32_t result32 = smallest32;
  const std::uint8_t saturated8 = std::numeric_limits<std::uint8_t>::max();
  const std::uint16_t reset16 = 0;
  const std::uint32_t previous32 = largest32 - 1;
  const bool matches = result8 == -1 &&
      choose(smallest16, 8, 7) == 7 && choose(smallest16, 8, 8) == smallest16 &&
      result32 == -2147483648LL && saturated8 == 255 && reset16 == 0 &&
      largest32 == 4294967295ULL && previous32 == 4294967294ULL;
  return std::printf("%d\n", matches ? 42 : 0) < 0 ? 1 : 0;
}

// @spatial
// @initcheck
// @koichiro
