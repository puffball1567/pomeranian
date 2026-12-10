// @koichiro
#include <array>
#include <cstdint>
#include <iostream>
#include <memory>
#include <string>
#include <vector>

using U8 = std::uint8_t;
using I64 = std::int64_t;

bool decide(I64 value) {
  std::cout << "decide " << value << '\n';
  return value == 1;
}

std::array<U8, 2> fixed_bytes(I64 value) {
  std::cout << "fixed " << value << '\n';
  return {41, 42};
}

int main() {
  const std::array<I64, 3> input{0, 1, 2};
  const std::array<U8, 2> saved{9, 10};
  const std::vector<U8> large{7, 8, 9};
  std::vector<U8> mixed;
  for (const auto value : input) {
    if (decide(value)) {
      const auto chunk = fixed_bytes(value);
      mixed.insert(mixed.end(), chunk.begin(), chunk.end());
    } else {
      mixed.insert(mixed.end(), large.begin(), large.end());
    }
  }
  std::cout << mixed.size() << ' ' << +mixed.at(0) << ' ' << +mixed.at(3) << ' ' << +mixed.at(7) << '\n';

  std::vector<I64> plain, nested;
  for (const auto value : input) {
    if (value != 0) plain.push_back(value);
    if (value == 2) nested.insert(nested.end(), {7, 8});
  }
  std::cout << plain.size() << ' ' << plain.at(0) << ' ' << plain.at(1) << '\n';
  std::cout << nested.size() << ' ' << nested.at(0) << ' ' << nested.at(1) << '\n';

  const std::array<std::unique_ptr<I64>, 3> boxes{
    std::make_unique<I64>(0), std::make_unique<I64>(1), std::make_unique<I64>(2)
  };
  std::vector<U8> boxed;
  I64 total = 0;
  for (const auto& owner : boxes) {
    const auto value = *owner;
    if (value == 1) boxed.insert(boxed.end(), saved.begin(), saved.end());
    if (value == 2) boxed.insert(boxed.end(), large.begin(), large.end());
    total += value;
  }
  std::cout << boxed.size() << ' ' << +boxed.at(0) << ' ' << +boxed.at(2) << ' '
            << +boxed.at(4) << ' ' << total << '\n';

  std::vector<I64> from_fixed;
  for (const auto value : input) {
    from_fixed.push_back(value);
    if (value != 0) from_fixed.push_back(value + 1);
  }
  std::cout << from_fixed.size() << ' ' << from_fixed.at(0) << ' '
            << from_fixed.at(1) << ' ' << from_fixed.at(4) << '\n';
  const std::array<I64, 2> consistent{0, 2};
  std::cout << consistent.size() << ' ' << consistent.at(0) << ' ' << consistent.at(1) << '\n';

  std::vector<std::string> words;
  for (const auto value : input) {
    switch (value) {
      case 0: break;
      case 1: words.emplace_back("first payload with independent storage"); break;
      default:
        words.emplace_back("second payload with independent storage");
        words.emplace_back("last payload with independent storage");
    }
  }
  std::cout << words.size() << ' ' << words.at(0) << ' ' << words.at(2) << '\n';
}
