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
  return value == 1;
}

std::array<U8, 2> fixed_bytes(I64 value) {
  std::cout << "fixed " << value << '\n';
  return {17, 18};
}

int main() {
  const std::array<I64, 2> input{1, 2};
  const std::array<U8, 2> saved{7, 8};
  const std::vector<U8> extra{9, 10};
  std::vector<U8> fixed;
  for (const auto value : input) {
    if (choose(value)) {
      fixed.push_back(42);
      const auto bytes = fixed_bytes(value);
      fixed.insert(fixed.end(), bytes.begin(), bytes.end());
    } else {
      fixed.push_back(43);
      fixed.insert(fixed.end(), saved.begin(), saved.end());
    }
  }
  std::cout << fixed.size() << ' ' << +fixed.at(0) << ' ' << +fixed.at(2)
            << ' ' << +fixed.at(3) << ' ' << +fixed.at(5) << '\n';

  std::vector<U8> mixed;
  for (const auto value : input) {
    if (value == 1) {
      mixed.push_back(81);
      mixed.insert(mixed.end(), saved.begin(), saved.end());
      mixed.push_back(82);
    } else {
      mixed.push_back(83);
      mixed.insert(mixed.end(), extra.begin(), extra.end());
      mixed.push_back(84);
    }
  }
  std::cout << mixed.size() << ' ' << +mixed.at(0) << ' ' << +mixed.at(3)
            << ' ' << +mixed.at(4) << ' ' << +mixed.at(7) << '\n';

  const std::array<std::unique_ptr<I64>, 2> boxes{
    std::make_unique<I64>(1), std::make_unique<I64>(2)
  };
  std::vector<U8> boxed;
  for (const auto& owner : boxes) {
    boxed.push_back(*owner == 1 ? U8{91} : U8{92});
    boxed.insert(boxed.end(), saved.begin(), saved.end());
  }
  std::cout << boxed.size() << ' ' << +boxed.at(0) << ' ' << +boxed.at(3) << ' ' << +boxed.at(5) << '\n';

  std::array<U8, 2049> left{}, right{};
  left.fill(5);
  right.fill(6);
  std::vector<U8> large;
  large.insert(large.end(), left.begin(), left.end());
  large.insert(large.end(), right.begin(), right.end());
  std::cout << large.size() << ' ' << +large.at(2048) << ' ' << +large.at(2049)
            << ' ' << +large.at(4097) << '\n';

  const std::vector<std::array<U8, 2049>> nested{left, right};
  std::cout << nested.size() << ' ' << +nested.at(0).at(2048) << ' ' << +nested.at(1).at(2048) << '\n';
}
