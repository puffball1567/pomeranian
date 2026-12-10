// @koichiro file
// @spatial file
// @initcheck file
#include <array>
#include <cstdint>
#include <iostream>
#include <numeric>

int main() {
  const std::array<std::uint64_t, 4> values{7, 8, 9, 18};
  const auto sum = std::accumulate(values.begin(), values.end(), std::uint64_t{0});
  std::cout << sum % 100 << '\n';
}
