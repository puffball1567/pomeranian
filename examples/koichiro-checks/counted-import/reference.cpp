// @koichiro
#include <array>
#include <cstdint>
#include <cstdio>

template <std::size_t N>
static std::uint64_t add(const std::array<std::uint64_t, N>& values,
                         std::uint64_t bias) noexcept {
  for (const auto value : values) bias += value;
  return bias;
}

int main() {
  const auto empty = add(std::array<std::uint64_t, 0>{}, 100);
  const auto total = empty == 100 ? add(std::array<std::uint64_t, 4>{1, 2, 3, 4}, 32) : 0;
  return std::printf("%llu\n", static_cast<unsigned long long>(total)) < 0 ? 1 : 0;
}

// @koichiro
// @spatial
// @initcheck
