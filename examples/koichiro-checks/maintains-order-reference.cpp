// @koichiro
#include <cstdint>
#include <cstdio>

static constexpr std::int64_t narrowed(std::int64_t start, std::int64_t end, std::int64_t candidate) noexcept {
  return end - (candidate >= -2 && candidate < end ? candidate : start);
}

int main() {
  const auto closed = 11 - 11;
  const auto reset = 8;
  const auto value = closed + narrowed(0, 30, 10) + narrowed(10, 18, 18) +
    narrowed(1, 20, 15) + narrowed(2, 3, -3) + reset;
  return std::printf("%lld\n", static_cast<long long>(value)) < 0 ? 1 : 0;
}

// @spatial
// @initcheck
// @koichiro
