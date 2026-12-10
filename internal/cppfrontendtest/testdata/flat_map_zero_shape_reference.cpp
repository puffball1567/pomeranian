// @koichiro
#include <array>
#include <cstdint>
#include <iostream>
#include <memory>
#include <string>
#include <vector>

using I64 = std::int64_t;
using U8 = std::uint8_t;

bool choose(I64 value) {
  std::cout << "choose " << value << '\n';
  return value == 0;
}

std::array<U8, 0> empty_byte(I64 value) {
  std::cout << "byte " << value << '\n';
  return {};
}

std::array<std::string, 0> empty_text(I64 value) {
  std::cout << "text " << value << '\n';
  return {};
}

std::vector<U8> empty_owning(I64 value) {
  std::cout << "owning " << value << '\n';
  return {};
}

int main() {
  const std::array<I64, 2> input{0, 1};
  std::vector<U8> appended;
  for (const auto value : input) {
    if (!choose(value)) static_cast<void>(empty_byte(value));
    appended.push_back(7);
  }
  std::cout << appended.size() << ' ' << +appended.at(0) << ' ' << +appended.at(1) << '\n';

  std::array<U8, 0> empty_fixed{};
  for (const auto value : input)
    if (value != 0) static_cast<void>(empty_byte(value));
  std::cout << empty_fixed.size() << '\n';

  std::vector<std::string> texts;
  for (const auto value : input)
    if (value != 0) static_cast<void>(empty_text(value));
  std::cout << texts.size() << '\n';

  std::vector<U8> dynamic;
  for (const auto value : input) {
    if (value != 0) static_cast<void>(empty_owning(value));
    dynamic.push_back(9);
  }
  std::cout << dynamic.size() << ' ' << +dynamic.at(0) << ' ' << +dynamic.at(1) << '\n';

  const std::array<std::unique_ptr<I64>, 2> boxes{
    std::make_unique<I64>(0), std::make_unique<I64>(1)
  };
  std::vector<U8> boxed;
  for (const auto& owner : boxes)
    if (*owner != 0) static_cast<void>(empty_byte(*owner));
  I64 total = 0;
  for (const auto& owner : boxes) total += *owner;
  std::cout << boxed.size() << ' ' << total << '\n';
}
