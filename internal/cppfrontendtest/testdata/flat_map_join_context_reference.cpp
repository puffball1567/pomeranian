// @koichiro
#include <array>
#include <cstdint>
#include <iostream>
#include <memory>
#include <string>
#include <vector>

using U8 = std::uint8_t;
using I64 = std::int64_t;

std::array<U8, 2> take(I64 value) {
  std::cout << "take " << value << '\n';
  return {41, 42};
}

int main() {
  const std::array<I64, 3> input{0, 1, 2};
  const std::array<U8, 1> small{9};
  const std::vector<U8> large{7, 8};
  std::vector<U8> mixed;
  for (const auto value : input) {
    if (value == 1) mixed.insert(mixed.end(), small.begin(), small.end());
    if (value == 2) mixed.insert(mixed.end(), large.begin(), large.end());
  }
  std::cout << mixed.size() << ' ' << +mixed.at(0) << ' ' << +mixed.at(1) << ' ' << +mixed.at(2) << '\n';

  std::vector<U8> same;
  for (const auto value : input) {
    const auto row = value == 0 ? small : std::array<U8, 1>{42};
    same.insert(same.end(), row.begin(), row.end());
  }
  std::cout << same.size() << ' ' << +same.at(0) << ' ' << +same.at(2) << '\n';

  std::vector<U8> called;
  for (const auto value : input) {
    if (value != 1) continue;
    const auto row = take(value);
    called.insert(called.end(), row.begin(), row.end());
  }
  std::cout << called.size() << ' ' << +called.at(0) << ' ' << +called.at(1) << '\n';

  std::vector<U8> spread;
  for (const auto value : input) {
    switch (value) {
      case 0: break;
      case 1:
        spread.insert(spread.end(), small.begin(), small.end());
        spread.push_back(43);
        break;
      default: spread.push_back(8); break;
    }
  }
  std::cout << spread.size() << ' ' << +spread.at(0) << ' ' << +spread.at(1) << ' ' << +spread.at(2) << '\n';

  const std::array<std::unique_ptr<I64>, 3> owners{
    std::make_unique<I64>(0), std::make_unique<I64>(1), std::make_unique<I64>(2)
  };
  const std::string label = "captured string with independent storage";
  const std::array<std::string, 1> fixed_words{label};
  const std::vector<std::string> owning_words{label, "tail"};
  std::vector<std::string> words;
  I64 total = 0;
  for (const auto& owner : owners) {
    total += *owner;
    if (*owner == 0) words.insert(words.end(), fixed_words.begin(), fixed_words.end());
    if (*owner == 2) words.insert(words.end(), owning_words.begin(), owning_words.end());
  }
  std::cout << words.at(0) << ' ' << words.size() << ' ' << words.at(2) << ' ' << total << '\n';
}
