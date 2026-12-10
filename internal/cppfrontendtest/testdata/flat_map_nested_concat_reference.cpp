// @koichiro
#include <array>
#include <cstdint>
#include <iostream>
#include <memory>
#include <vector>

using U8 = std::uint8_t;
using I64 = std::int64_t;

bool choose(I64 value) {
  std::cout << "choose " << value << '\n';
  return value == 0;
}

std::array<U8, 2> take(I64 value) {
  std::cout << "take " << value << '\n';
  return {17, 18};
}

int main() {
  const std::array<I64, 2> input{0, 1};
  const std::array<U8, 2> saved{7, 8};
  const std::vector<U8> extra{9, 10};
  std::vector<U8> fixed;
  for (std::size_t i = 0; i < input.size(); ++i) {
    fixed.insert(fixed.end(), {30, 31});
    fixed.insert(fixed.end(), saved.begin(), saved.end());
    fixed.push_back(32);
  }
  std::cout << fixed.size() << ' ' << +fixed.at(0) << ' ' << +fixed.at(1)
            << ' ' << +fixed.at(3) << ' ' << +fixed.at(4) << '\n';

  std::vector<U8> selected;
  for (const auto value : input) {
    selected.push_back(40);
    if (choose(value)) {
      selected.push_back(41);
      const auto chunk = take(value);
      selected.insert(selected.end(), chunk.begin(), chunk.end());
    } else {
      selected.push_back(42);
      selected.insert(selected.end(), extra.begin(), extra.end());
    }
  }
  std::cout << selected.size() << ' ' << +selected.at(0) << ' ' << +selected.at(1)
            << ' ' << +selected.at(3) << ' ' << +selected.at(5) << ' ' << +selected.at(7) << '\n';

  const std::array<std::unique_ptr<I64>, 2> boxes{
    std::make_unique<I64>(0), std::make_unique<I64>(1)
  };
  std::vector<U8> boxed;
  for (const auto& owner : boxes) {
    boxed.push_back(*owner == 0 ? U8{50} : U8{53});
    boxed.insert(boxed.end(), {51, 52});
    boxed.insert(boxed.end(), saved.begin(), saved.end());
  }
  std::cout << boxed.size() << ' ' << +boxed.at(0) << ' ' << +boxed.at(2)
            << ' ' << +boxed.at(4) << ' ' << +boxed.at(5) << '\n';

  std::vector<U8> spread;
  for (const auto value : input) {
    spread.insert(spread.end(), {60, 61});
    if (value == 0) spread.insert(spread.end(), saved.begin(), saved.end());
    else spread.insert(spread.end(), extra.begin(), extra.end());
  }
  std::cout << spread.size() << ' ' << +spread.at(0) << ' ' << +spread.at(1)
            << ' ' << +spread.at(3) << ' ' << +spread.at(6) << ' ' << +spread.at(7) << '\n';

  std::array<U8, 2049> left{}, right{};
  left.fill(5);
  right.fill(6);
  std::vector<U8> large{70};
  large.insert(large.end(), left.begin(), left.end());
  large.insert(large.end(), right.begin(), right.end());
  std::cout << large.size() << ' ' << +large.at(0) << ' ' << +large.at(2049)
            << ' ' << +large.at(2050) << ' ' << +large.at(4098) << '\n';
}
