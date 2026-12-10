// @koichiro
#include <array>
#include <cstddef>
#include <cstdint>
#include <iostream>
#include <limits>
#include <memory>
#include <vector>

using I64 = std::int64_t;
using U8 = std::uint8_t;
using I8 = std::int8_t;
using U64 = std::uint64_t;

U8 byte_value(I64 value) {
  std::cout << "byte " << value << '\n';
  return static_cast<U8>(value + 10);
}

int main() {
  const std::array<I64, 2> input{0, 1};
  std::vector<U8> mixed;
  for (const auto value : input) {
    mixed.insert(mixed.end(), {41, byte_value(value), 42});
  }
  std::cout << mixed.size();
  for (const auto item : mixed) std::cout << ' ' << +item;
  std::cout << '\n';

  const std::array<U8, 1> typed{9};
  std::vector<U8> joined;
  for (const auto value : input) {
    if (value == 0) joined.insert(joined.end(), {7, typed.at(0)});
    else joined.push_back(8);
  }
  std::cout << joined.size() << ' ' << +joined.at(0) << ' ' << +joined.at(1)
            << ' ' << +joined.at(2) << '\n';

  std::array<U8, 4> fixed{};
  for (std::size_t index = 0; index < input.size(); ++index) {
    fixed.at(2 * index) = 31;
    fixed.at(2 * index + 1) = static_cast<U8>(input.at(index) + 3);
  }
  std::cout << fixed.size();
  for (const auto item : fixed) std::cout << ' ' << +item;
  std::cout << '\n';

  const std::array<std::unique_ptr<I64>, 2> owners{
    std::make_unique<I64>(0), std::make_unique<I64>(1)
  };
  const I8 fallback = -9;
  std::vector<I8> boxed;
  for (const auto& owner : owners) {
    if (*owner != 0) boxed.insert(boxed.end(), {-128, fallback});
  }
  I64 total = 0;
  for (const auto& owner : owners) total += *owner;
  std::cout << boxed.size() << ' ' << +boxed.at(0) << ' ' << +boxed.at(1) << ' ' << total << '\n';

  const U64 ten = 10;
  std::vector<U64> wide;
  for (const auto value : input) {
    if (value == 0) wide.insert(wide.end(), {std::numeric_limits<U64>::max(), ten});
  }
  std::cout << wide.size() << ' ' << wide.at(0) << ' ' << wide.at(1) << '\n';

  const float small = 1.25F;
  std::vector<float> floats;
  for (const auto value : input) {
    if (value == 0) floats.insert(floats.end(), {2.5F, small});
    else floats.push_back(3.0F);
  }
  std::cout << std::boolalpha << floats.size() << ' ' << (floats.at(0) == 2.5F)
            << ' ' << (floats.at(1) == 1.25F) << ' ' << (floats.at(2) == 3.0F) << '\n';
}
