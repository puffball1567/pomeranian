// @koichiro
#include <array>
#include <cstddef>
#include <cstdint>
#include <iostream>
#include <memory>
#include <vector>

using I64 = std::int64_t;
using U8 = std::uint8_t;
using I8 = std::int8_t;
using U16 = std::uint16_t;

U8 mark_value(I64 value) {
  std::cout << "value " << value << '\n';
  return static_cast<U8>(value + 20);
}

std::array<U8, 1> mark_fixed(I64 value) {
  std::cout << "fixed " << value << '\n';
  return {static_cast<U8>(value + 10)};
}

std::vector<U16> mark_owning(I64 value) {
  std::cout << "owning " << value << '\n';
  return {static_cast<U16>(value + 300)};
}

int main() {
  const std::array<I64, 2> input{0, 1};
  std::vector<U8> mixed;
  for (const auto value : input) {
    mixed.push_back(mark_value(value));
    mixed.push_back(41);
    const auto chunk = mark_fixed(value);
    mixed.insert(mixed.end(), chunk.begin(), chunk.end());
    mixed.push_back(42);
  }
  std::cout << mixed.size();
  for (const auto item : mixed) std::cout << ' ' << +item;
  std::cout << '\n';

  const std::array<U8, 1> narrow{5};
  std::vector<U8> suffix;
  for (std::size_t i = 0; i < input.size(); ++i) {
    suffix.insert(suffix.end(), narrow.begin(), narrow.end());
    suffix.push_back(1 + 2);
    suffix.push_back(4);
  }
  std::cout << suffix.size() << ' ' << +suffix.at(0) << ' ' << +suffix.at(1)
            << ' ' << +suffix.at(5) << '\n';

  std::vector<U16> joined;
  for (const auto value : input) {
    if (value == 0) {
      joined.push_back(70);
      const auto chunk = mark_owning(value);
      joined.insert(joined.end(), chunk.begin(), chunk.end());
      joined.push_back(71);
    } else {
      joined.push_back(72);
    }
  }
  std::cout << joined.size() << ' ' << joined.at(0) << ' ' << joined.at(1)
            << ' ' << joined.at(2) << ' ' << joined.at(3) << '\n';

  const std::array<U8, 4> fixed{31, 3, 31, 4};
  std::cout << fixed.size();
  for (const auto item : fixed) std::cout << ' ' << +item;
  std::cout << '\n';

  const std::array<std::unique_ptr<I64>, 3> owners{
    std::make_unique<I64>(0), std::make_unique<I64>(1), std::make_unique<I64>(2)
  };
  const std::array<I8, 1> prefix{-7};
  std::vector<I8> boxed;
  for (const auto& owner : owners) {
    if (*owner == 1) {
      boxed.insert(boxed.end(), prefix.begin(), prefix.end());
      boxed.push_back(-128);
    } else if (*owner == 2) {
      boxed.push_back(-9);
    }
  }
  I64 total = 0;
  for (const auto& owner : owners) total += *owner;
  std::cout << boxed.size() << ' ' << +boxed.at(0) << ' ' << +boxed.at(1)
            << ' ' << +boxed.at(2) << ' ' << total << '\n';

  const std::array<float, 1> base{1.25F};
  std::vector<float> floats;
  for (const auto value : input) {
    if (value == 0) {
      floats.push_back(2.5F);
      floats.insert(floats.end(), base.begin(), base.end());
    } else {
      floats.push_back(3.0F);
    }
  }
  std::cout << std::boolalpha << floats.size() << ' ' << (floats.at(0) == 2.5F)
            << ' ' << (floats.at(1) == 1.25F) << ' ' << (floats.at(2) == 3.0F) << '\n';

  std::array<U8, 4096> wide{};
  wide.fill(3);
  std::vector<U8> overflow{2};
  overflow.insert(overflow.end(), wide.begin(), wide.end());
  overflow.push_back(4);
  std::cout << overflow.size() << ' ' << +overflow.at(0) << ' ' << +overflow.at(4096)
            << ' ' << +overflow.at(4097) << '\n';
}
