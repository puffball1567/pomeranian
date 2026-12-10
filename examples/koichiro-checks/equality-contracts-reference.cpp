// @koichiro
#include <cstdint>
#include <cstdio>
#include <limits>

static std::int64_t compare(std::uint16_t left, std::uint16_t right, bool allowed = true) noexcept {
  if (!allowed || left != right) return 0;
  return static_cast<std::int64_t>(left) + right;
}

int main() {
  constexpr auto largest32 = std::numeric_limits<std::uint32_t>::max();
  constexpr auto smallest8 = std::numeric_limits<std::int8_t>::min();
  const bool ok = compare(65535, 65535) == 131070 &&
      compare(21, 21) == 42 && compare(21, 20) == 0 && compare(21, 21, false) == 0 &&
      compare(7, 7) == 14 && compare(6, 7) == 0 &&
      compare(3, 3) == 6 && compare(3, 2) == 0 &&
      compare(4, 4) == 8 && compare(4, 5) == 0 &&
      largest32 == 4294967295ULL && smallest8 == -128;
  return std::printf("%d\n", ok ? 42 : 0) < 0 ? 1 : 0;
}

// @spatial
// @initcheck
// @koichiro
