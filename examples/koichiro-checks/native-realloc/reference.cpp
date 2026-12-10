// @koichiro file
// @spatial file
// @initcheck file
#include <array>
#include <cstdint>
#include <iostream>
#include <numeric>

int main(int argc, char**) {
  const std::array<std::uint64_t, 4> values{3, 7, 9, 13};
  const auto initial = std::accumulate(values.begin(), values.end(), std::uint64_t{0}) % 100;
  const std::uint64_t bonus = argc == 1 ? 10 : 0;
  std::cout << initial + bonus << '\n';
}
