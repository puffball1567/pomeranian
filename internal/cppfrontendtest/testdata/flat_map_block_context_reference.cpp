// @koichiro
#include <array>
#include <cstdint>
#include <iostream>
#include <memory>
#include <string>
#include <vector>

using U8 = std::uint8_t;
using I64 = std::int64_t;

U8 tap(I64 value) {
  std::cout << "take " << value << '\n';
  return value == 1 ? 41 : 42;
}

int main() {
  const std::array<I64, 3> input{0, 1, 2};
  std::vector<U8> variable;
  for (std::size_t i = 0; i < input.size(); ++i) {
    if (input.at(i) == 0) continue;
    variable.push_back(tap(static_cast<I64>(i)));
    if (input.at(i) != 1) variable.push_back(43);
  }
  std::cout << variable.size() << ' ' << +variable.at(0) << ' '
            << +variable.at(1) << ' ' << +variable.at(2) << '\n';

  std::vector<U8> picked, same;
  for (const auto value : input) {
    switch (value) {
      case 0: picked.insert(picked.end(), {7, 8}); break;
      case 1: break;
      default: picked.push_back(9); break;
    }
    const auto chunk = value == 0 ? std::array<U8, 2>{10, 11} : std::array<U8, 2>{12, 13};
    same.insert(same.end(), chunk.begin(), chunk.end());
  }
  const std::vector<U8> zeros;
  std::cout << +picked.at(0) << ' ' << +picked.at(1) << ' ' << +picked.at(2) << ' '
            << same.size() << ' ' << +same.at(5) << ' ' << zeros.size() << '\n';

  const std::vector<I64> empty;
  std::vector<U8> skipped;
  for (const auto value : empty)
    if (value != 0) skipped.push_back(tap(value));
  std::cout << skipped.size() << '\n';

  const std::array<std::unique_ptr<I64>, 3> owners{
    std::make_unique<I64>(0), std::make_unique<I64>(1), std::make_unique<I64>(2)
  };
  const std::string label = "captured string with independent storage";
  std::vector<std::string> words;
  I64 total = 0;
  for (const auto& owner : owners) {
    total += *owner;
    if (*owner == 1) continue;
    words.push_back(label);
    if (*owner == 2) words.push_back("tail");
  }
  std::cout << words.at(0) << ' ' << words.size() << ' ' << words.at(2) << ' ' << total << '\n';
}
