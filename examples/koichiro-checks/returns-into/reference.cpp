#include <array>
#include <cstdint>
#include <cstdio>
#include <optional>

template <std::size_t N>
static std::optional<std::uint64_t> select(const std::array<std::uint64_t, N>& values,
                                           std::uint64_t index) noexcept {
  if (index >= values.size()) return std::nullopt;
  return values.at(index);
}

int main() {
  const std::array<std::uint64_t, 4> values{11, 21, 30, 31};
  const auto first = select(values, 0);
  const auto last = select(values, 3);
  const auto one_past = select(values, values.size());
  const auto missing = select(values, values.size() + 1);
  const auto empty = select(std::array<std::uint64_t, 0>{}, 0);
  const auto result = first && last && !one_past && !missing && !empty ? *first + *last : 0;
  return std::printf("%llu\n", static_cast<unsigned long long>(result)) < 0 ? 1 : 0;
}

// @koichiro
// @spatial
// @initcheck
// @refcheck
