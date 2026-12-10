// @koichiro
#include <array>
#include <cstdint>
#include <iostream>
#include <limits>
#include <memory>
#include <vector>

using I64 = std::int64_t;
using U8 = std::uint8_t;
using I8 = std::int8_t;
using U16 = std::uint16_t;
using U64 = std::uint64_t;

std::array<U8, 1> fixed_part(I64 value) {
  std::cout << "fixed " << value << '\n';
  return {static_cast<U8>(value + 10)};
}

U8 mark_byte(I64 value) {
  std::cout << "byte " << value << '\n';
  return static_cast<U8>(value + 20);
}

std::vector<U16> owning_part(I64 value) {
  std::cout << "owning " << value << '\n';
  return {static_cast<U16>(value + 300)};
}

int main() {
  const std::array<I64, 2> input{0, 1};
  std::vector<U8> packed;
  for (const auto value : input) {
    packed.insert(packed.end(), {7, 8});
    const auto part = fixed_part(value);
    packed.insert(packed.end(), part.begin(), part.end());
    packed.push_back(mark_byte(value));
  }
  std::cout << packed.size();
  for (const auto item : packed) std::cout << ' ' << +item;
  std::cout << '\n';

  std::vector<U16> joined;
  for (const auto value : input) {
    if (value == 0) {
      joined.push_back(1);
      const auto part = owning_part(value);
      joined.insert(joined.end(), part.begin(), part.end());
      joined.push_back(2);
    } else {
      joined.push_back(3);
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

  const std::array<U64, 2> wide{std::numeric_limits<U64>::max(), 10};
  std::cout << wide.size() << ' ' << wide.at(0) << ' ' << wide.at(1) << '\n';
  const std::array<I64, 1> defaults{4};
  std::cout << defaults.size() << ' ' << defaults.at(0) << '\n';
}
