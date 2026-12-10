// @koichiro
#include <array>
#include <cstdint>
#include <iostream>
#include <limits>
#include <string>
#include <vector>

using I64 = std::int64_t;
using U8 = std::uint8_t;
using U16 = std::uint16_t;
using U64 = std::uint64_t;

std::array<U8, 1> fixed_part(I64 value) {
  std::cout << "fixed " << value << '\n';
  return {static_cast<U8>(value + 10)};
}

bool choose(I64 value) {
  std::cout << "choose " << value << '\n';
  return value == 0;
}

std::vector<U16> owning_part(I64 value) {
  std::cout << "owning " << value << '\n';
  return {static_cast<U16>(value + 300)};
}

int main() {
  const std::array<I64, 2> input{0, 1};
  std::vector<U8> packed;
  for (const auto value : input) {
    packed.push_back(41);
    const auto part = fixed_part(value);
    packed.insert(packed.end(), part.begin(), part.end());
    packed.push_back(42);
  }
  std::cout << packed.size();
  for (const auto item : packed) std::cout << ' ' << +item;
  std::cout << '\n';

  const std::array<U8, 1> small{7};
  std::vector<U8> spread;
  for ([[maybe_unused]] const auto value : input) {
    spread.insert(spread.end(), {50, 51});
    spread.insert(spread.end(), small.begin(), small.end());
    spread.insert(spread.end(), {52, 53});
  }
  std::cout << spread.size() << ' ' << +spread.at(0) << ' ' << +spread.at(1)
            << ' ' << +spread.at(2) << ' ' << +spread.at(3) << ' ' << +spread.at(9) << '\n';

  const std::array<U16, 1> tail{9};
  std::vector<U16> selected;
  for (const auto value : input) {
    selected.push_back(71);
    if (choose(value)) {
      selected.push_back(72);
      const auto part = owning_part(value);
      selected.insert(selected.end(), part.begin(), part.end());
    } else {
      selected.push_back(73);
      selected.insert(selected.end(), tail.begin(), tail.end());
    }
  }
  std::cout << selected.size();
  for (const auto item : selected) std::cout << ' ' << item;
  std::cout << '\n';

  const std::array<U8, 4> fixed{31, 3, 31, 4};
  std::cout << fixed.size();
  for (const auto item : fixed) std::cout << ' ' << +item;
  std::cout << '\n';

  const std::array<U64, 2> wide{std::numeric_limits<U64>::max(), 10};
  std::cout << wide.size() << ' ' << wide.at(0) << ' ' << wide.at(1) << '\n';

  std::vector<U8> large(4096, 5);
  large.push_back(2);
  std::cout << large.size() << ' ' << +large.at(0) << ' ' << +large.at(4096) << '\n';

  std::vector<std::string> words;
  for ([[maybe_unused]] const auto value : input) {
    words.push_back(std::string("pre").append("fix"));
    words.push_back("!");
  }
  std::cout << words.size() << ' ' << words.at(0) << ' ' << words.at(3) << '\n';
}
