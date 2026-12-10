// @koichiro file
// @spatial file
// @initcheck file
#include <array>
#include <cstdint>
#include <iostream>
#include <numeric>

int main() {
  const std::array<std::uint64_t, 0> empty{};
  const std::array<std::uint64_t, 4> values{7, 8, 9, 8};
  const auto bonus = std::uint64_t{10};
  const auto result = std::accumulate(empty.begin(), empty.end(), bonus) == bonus
      ? std::accumulate(values.begin(), values.end(), bonus)
      : std::uint64_t{0};
  std::cout << result << '\n';
}
