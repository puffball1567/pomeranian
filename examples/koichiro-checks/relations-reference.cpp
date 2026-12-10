// @koichiro
#include <cstdint>
#include <cstdio>

static std::int64_t width(std::int64_t start, std::int64_t end) noexcept {
  if (start >= end) return 0;
  return end - start;
}

int main() {
  const auto total = width(-2, 19) + width(3, 24) + width(9, 8) +
    width(-2147483648LL, -2147483648LL);
  return std::printf("%lld\n", static_cast<long long>(total)) < 0 ? 1 : 0;
}

// @spatial
// @initcheck
// @koichiro
