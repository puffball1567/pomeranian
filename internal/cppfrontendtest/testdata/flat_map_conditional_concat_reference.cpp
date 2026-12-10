// @koichiro
#include <array>
#include <cstdint>
#include <iostream>
#include <memory>
#include <vector>

using I64 = std::int64_t;
using U8 = std::uint8_t;
using U16 = std::uint16_t;

bool choose(I64 value) {
  std::cout << "choose " << value << '\n';
  return value == 0;
}

std::array<U8, 1> fixed_part(I64 value) {
  std::cout << "fixed " << value << '\n';
  return {static_cast<U8>(value + 10)};
}

std::vector<U16> owning_part(I64 value) {
  std::cout << "owning " << value << '\n';
  return {static_cast<U16>(value + 300)};
}

int main() {
  const std::array<I64, 2> input{0, 1};
  const U8 tail = 9;
  std::vector<U8> packed;
  for (const auto value : input) {
    const auto selected = choose(value) ? std::array<U8, 1>{81} : fixed_part(value);
    packed.insert(packed.end(), selected.begin(), selected.end());
    packed.push_back(82);
    packed.push_back(tail);
  }
  std::cout << packed.size();
  for (const auto item : packed) std::cout << ' ' << +item;
  std::cout << '\n';

  std::vector<U16> owning;
  for (const auto value : input) {
    if (!choose(value)) {
      const auto selected = owning_part(value);
      owning.insert(owning.end(), selected.begin(), selected.end());
    }
    owning.push_back(72);
  }
  std::cout << owning.size() << ' ' << owning.at(0) << ' ' << owning.at(1)
            << ' ' << owning.at(2) << '\n';

  const std::array<U8, 4> fixed{31, tail, 32, tail};
  std::cout << fixed.size();
  for (const auto item : fixed) std::cout << ' ' << +item;
  std::cout << '\n';

  std::vector<U8> empty_receiver;
  for (const auto value : input) {
    static_cast<void>(choose(value));
    empty_receiver.push_back(static_cast<U8>(value + 4));
  }
  std::cout << empty_receiver.size() << ' ' << +empty_receiver.at(0)
            << ' ' << +empty_receiver.at(1) << '\n';

  const std::array<std::unique_ptr<I64>, 2> boxes{
    std::make_unique<I64>(0), std::make_unique<I64>(1)
  };
  std::vector<U8> boxed;
  for (const auto& owner : boxes) {
    if (*owner == 0) boxed.push_back(91);
    else boxed.insert(boxed.end(), {92, 93});
    boxed.push_back(tail);
  }
  I64 total = 0;
  for (const auto& owner : boxes) total += *owner;
  std::cout << boxed.size();
  for (const auto item : boxed) std::cout << ' ' << +item;
  std::cout << ' ' << total << '\n';
}
