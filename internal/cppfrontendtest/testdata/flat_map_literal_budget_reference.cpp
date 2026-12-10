// @koichiro
#include <array>
#include <cstdint>
#include <iostream>
#include <memory>
#include <vector>

using U8 = std::uint8_t;
using I64 = std::int64_t;
using Row = std::array<U8, 2049>;
using A1 = std::array<U8, 1>;
using A2 = std::array<A1, 1>;
using A3 = std::array<A2, 1>;
using A4 = std::array<A3, 1>;
using A5 = std::array<A4, 1>;
using A6 = std::array<A5, 1>;
using A7 = std::array<A6, 1>;
using Deep = std::array<A7, 1>;

bool choose(I64 value) {
  std::cout << "choose " << value << '\n';
  return value == 0;
}

int main() {
  const std::array<I64, 2> input{0, 1};
  Row left{}, right{};
  left.fill(5);
  right.fill(6);
  std::vector<Row> plain, selected, boxed;
  for (std::size_t i = 0; i < input.size(); ++i) {
    plain.push_back(left);
    plain.push_back(right);
  }
  std::cout << plain.size() << ' ' << +plain.at(0).at(2048) << ' ' << +plain.at(3).at(2048) << '\n';

  for (const auto value : input) {
    if (choose(value)) selected.push_back(left);
    selected.push_back(right);
  }
  std::cout << selected.size() << ' ' << +selected.at(0).at(2048) << ' ' << +selected.at(2).at(2048) << '\n';

  const std::array<std::unique_ptr<I64>, 2> boxes{
    std::make_unique<I64>(0), std::make_unique<I64>(1)
  };
  I64 total = 0;
  for (const auto& owner : boxes) {
    const auto value = *owner;
    if (value != 0) {
      boxed.push_back(left);
      boxed.push_back(right);
    }
    total += value;
  }
  std::cout << boxed.size() << ' ' << +boxed.at(0).at(2048) << ' ' << +boxed.at(1).at(2048) << ' ' << total << '\n';

  const std::vector<Row> from_fixed{right, left};
  std::cout << from_fixed.size() << ' ' << +from_fixed.at(0).at(2048) << ' ' << +from_fixed.at(1).at(2048) << '\n';

  Deep marker{};
  marker[0][0][0][0][0][0][0][0] = 19;
  std::vector<Deep> marked;
  for (const auto value : input) {
    if (value != 0) marked.push_back(marker);
  }
  std::cout << marked.size() << ' ' << +marked.at(0)[0][0][0][0][0][0][0][0] << '\n';

  const std::vector<std::array<U8, 2>> small{{1, 2}, {3, 4}, {1, 2}, {3, 4}};
  std::cout << small.size() << ' ' << +small.at(0).at(1) << ' ' << +small.at(3).at(0) << '\n';
}
