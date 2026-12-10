// @koichiro
#include <array>
#include <cstdint>
#include <iostream>
#include <memory>
#include <string>
#include <vector>

using U8 = std::uint8_t;
using I64 = std::int64_t;

U8 tap(const char* label, I64 value) {
  std::cout << label << ' ' << value << '\n';
  return 42;
}

int main() {
  const std::array<I64, 2> fixed{1, 2};
  std::array<U8, 4> pairs{};
  for (std::size_t i = 0; i < fixed.size(); ++i) {
    pairs.at(i * 2) = fixed.at(i) == 1 ? 41 : 42;
    pairs.at(i * 2 + 1) = 7;
  }
  const std::array<U8, 0> discarded{};
  const std::array<I64, 0> empty{};
  std::vector<U8> unvisited;
  for (const auto value : empty) {
    unvisited.push_back(tap("empty", value));
    unvisited.push_back(7);
  }
  std::cout << +pairs.at(0) << ' ' << +pairs.at(1) << ' ' << +pairs.at(2) << ' '
            << +pairs.at(3) << ' ' << discarded.size() << ' ' << unvisited.size() << '\n';

  const std::vector<I64> dynamic{0, 1, 2};
  std::vector<U8> variable;
  for (std::size_t i = 0; i < dynamic.size(); ++i) {
    if (dynamic.at(i) == 0) continue;
    variable.insert(variable.end(), {tap("dynamic", static_cast<I64>(i)), 43});
  }
  std::cout << variable.size() << ' ' << +variable.at(0) << ' ' << +variable.at(3) << '\n';

  std::vector<U8> from_fixed;
  for (const auto value : fixed)
    if (value != 1) from_fixed.push_back(tap("fixed", value));
  const std::vector<U8> nothing;
  const std::array<U8, 1> saved{9};
  const std::vector<U8> known{11, 12};
  std::vector<U8> mixed, copied;
  for (const auto value : dynamic) {
    mixed.push_back(value == 2 ? U8{7} : saved.at(0));
    copied.insert(copied.end(), known.begin(), known.end());
  }
  std::cout << from_fixed.size() << ' ' << +from_fixed.at(0) << ' ' << nothing.size() << ' '
            << +mixed.at(0) << ' ' << +mixed.at(2) << ' ' << copied.size() << '\n';

  const std::array<std::unique_ptr<I64>, 3> owners{
    std::make_unique<I64>(1), std::make_unique<I64>(2), std::make_unique<I64>(3)
  };
  const std::string label = "captured text with independent storage";
  std::vector<std::string> kept;
  std::vector<U8> bytes;
  I64 total = 0;
  for (const auto& owner : owners) {
    if (*owner != 2) kept.push_back(label);
    bytes.insert(bytes.end(), {3, 4});
    total += *owner;
  }
  std::cout << kept.at(0) << ' ' << kept.size() << ' ' << +bytes.at(0) << ' '
            << +bytes.at(5) << ' ' << total << '\n';
}
