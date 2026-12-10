// @koichiro file
// @spatial file
// @initcheck file
#include <bit>
#include <cstdint>
#include <iostream>
#include <vector>

int main() {
  std::int64_t counter = 19;
  const std::vector<std::int64_t> first{19, ++counter};
  const std::vector<std::int64_t> second{++counter, 2};
  const std::vector<double> samples{-0.0, 4.5};
  const std::vector<std::uint16_t> empty;
  const auto answer = counter == 21 && first.at(1) == 20 && samples.at(1) == 4.5
    && std::bit_cast<std::uint64_t>(samples.at(0)) == (std::uint64_t{1} << 63)
    && empty.empty() ? first.at(0) + second.at(0) + second.at(1) : 0;
  std::cout << answer << '\n';
}
