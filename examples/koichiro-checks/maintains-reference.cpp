// @koichiro
#include <cstdint>
#include <cstdio>
#include <limits>

static std::int64_t adjusted(std::int64_t candidate) noexcept {
  return candidate < -2 ? 18 : candidate;
}

static std::int64_t translated(std::int64_t offset) noexcept {
  if (offset < -3 || offset == std::numeric_limits<std::int64_t>::max()) return 0;
  return offset + 1;
}

int main() {
  const auto total = adjusted(24) + adjusted(-3) + translated(-3) +
    translated(std::numeric_limits<std::int64_t>::max()) + 2;
  return std::printf("%lld\n", static_cast<long long>(total)) < 0 ? 1 : 0;
}

// @spatial
// @initcheck
// @koichiro
