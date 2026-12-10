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
  const auto normal = std::accumulate(values.begin(), values.end(), std::uint64_t{0});
  const auto recovered = normal + 10;
  const auto recoveredEmpty = std::accumulate(empty.begin(), empty.end(), std::uint64_t{0}) + 10;
  std::cout << normal + recovered + recoveredEmpty << '\n';
}
