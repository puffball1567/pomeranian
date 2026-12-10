// @koichiro file
// @spatial file
// @initcheck file
#include <array>
#include <cstdint>
#include <iostream>
#include <numeric>

int main() {
  const std::array<std::uint64_t, 4> values{9, 11, 13, 9};
  std::cout << std::accumulate(values.begin(), values.end(), std::uint64_t{0}) << '\n';
}
