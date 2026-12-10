#include <cstdint>
#include <cstdio>
#include <memory>

static std::uint64_t adjust(std::uint64_t value) {
  const auto owned = std::make_unique<std::uint64_t>(value);
  return *owned + 2;
}

int main() {
  return std::printf("%llu\n", static_cast<unsigned long long>(adjust(40))) < 0 ? 1 : 0;
}

// @koichiro
// @spatial
// @initcheck
