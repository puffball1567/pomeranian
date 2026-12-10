// @koichiro
#include <array>
#include <cstdint>
#include <iostream>
#include <memory>
#include <string>
#include <vector>

using I64 = std::int64_t;
using U8 = std::uint8_t;

std::vector<std::string> words(I64 value) {
  if (value == 0) return {};
  return {"long string with independent storage", "tail"};
}

int main() {
  std::cout << "input\n";
  const std::array<I64, 2> input{3, 4};
  std::cout << "choose\n";
  std::vector<I64> numbered;
  for (std::size_t i = 0; i < input.size(); ++i) {
    const auto value = input.at(i);
    std::cout << "item " << value << ' ' << i << '\n';
    numbered.push_back(value + static_cast<I64>(i));
  }
  std::cout << numbered.at(0) << ' ' << numbered.at(1) << '\n';

  std::vector<U8> repeated, overloaded;
  for (const auto value : std::array<U8, 2>{2, 3}) {
    repeated.insert(repeated.end(), {value, value});
    overloaded.insert(overloaded.end(), {value, 255});
  }
  const std::vector<I64> through_variable{5};
  std::cout << repeated.size() << ' ' << +repeated.at(3) << ' ' << +overloaded.at(3)
            << ' ' << through_variable.at(0) << '\n';

  std::vector<std::string> text;
  for (const auto value : std::array<I64, 2>{0, 1}) {
    const auto chunk = words(value);
    text.insert(text.end(), chunk.begin(), chunk.end());
  }
  const auto indirect = words(1);
  std::cout << text.size() << ' ' << text.at(0) << ' ' << indirect.at(1) << '\n';

  auto state = std::make_unique<I64>(40);
  const auto update = [&state](I64 value) {
    const auto previous = *state;
    *state = value;
    return std::array<I64, 2>{previous, value};
  };
  std::vector<I64> counters;
  for (const auto value : std::array<I64, 2>{1, 2}) {
    const auto chunk = update(value);
    counters.insert(counters.end(), chunk.begin(), chunk.end());
  }
  const auto final = update(0);
  std::cout << counters.at(0) << ' ' << counters.at(2) << ' ' << final.at(0) << '\n';

  const auto discard = [](I64 value) {
    std::cout << "discard " << value << '\n';
    return std::array<I64, 0>{};
  };
  const std::vector<I64> none;
  const auto skipped = discard(7);
  const std::array<I64, 4> fixed{1, 2, 2, 3};
  std::vector<I64> big;
  for (std::size_t i = 0; i < 2049; ++i) {
    big.insert(big.end(), {7, 8});
  }
  std::cout << none.size() << ' ' << skipped.size() << ' ' << fixed.size() << ' '
            << fixed.at(3) << ' ' << big.size() << ' ' << big.at(4097) << '\n';
}
