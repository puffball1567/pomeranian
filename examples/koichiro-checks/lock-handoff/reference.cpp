// @koichiro file
// @spatial file
// @initcheck file
#include <array>
#include <cstdint>
#include <iostream>
#include <numeric>

int main() {
  const std::array<std::uint64_t, 0> empty{};
  const std::array<std::uint64_t, 4> values{9, 11, 13, 9};
  const auto zero = std::uint64_t{0};
  const auto result = std::accumulate(empty.begin(), empty.end(), zero) == zero
      ? std::accumulate(values.begin(), values.end(), zero)
      : zero;
  std::cout << result << '\n';
}
