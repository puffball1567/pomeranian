// @koichiro
#include <array>
#include <cstdint>
#include <iostream>
#include <memory>
#include <string>
#include <vector>

using U8 = std::uint8_t;
using I64 = std::int64_t;

bool decide(I64 value) {
  std::cout << "choose " << value << '\n';
  return value != 0;
}

std::array<U8, 2> take(I64 value) {
  std::cout << "take " << value << '\n';
  return {41, 42};
}

std::vector<U8> load(I64 value) {
  std::cout << "load " << value << '\n';
  return {43};
}

int main() {
  const std::array<I64, 3> input{0, 1, 2};
  std::vector<U8> chosen;
  for (const auto value : input) {
    if (decide(value)) {
      const auto row = take(value);
      chosen.insert(chosen.end(), row.begin(), row.end());
    } else {
      const auto row = load(value);
      chosen.insert(chosen.end(), row.begin(), row.end());
    }
  }
  std::cout << chosen.size() << ' ' << +chosen.at(0) << ' ' << +chosen.at(1) << ' ' << +chosen.at(4) << '\n';

  const std::array<U8, 1> saved{9};
  const std::vector<U8> large{7, 8};
  std::vector<U8> nested, same, block;
  for (const auto value : input) {
    if (value == 1) nested.insert(nested.end(), saved.begin(), saved.end());
    if (value == 2) nested.insert(nested.end(), {42, 43});
    const auto row = value == 0 ? saved : std::array<U8, 1>{42};
    same.insert(same.end(), row.begin(), row.end());
    if (value == 2) block.insert(block.end(), large.begin(), large.end());
    else block.push_back(value == 0 ? saved.at(0) : U8{43});
  }
  std::cout << nested.size() << ' ' << +nested.at(0) << ' ' << +nested.at(1) << ' ' << +nested.at(2) << '\n';
  std::cout << same.size() << ' ' << +same.at(0) << ' ' << +same.at(2) << '\n';
  std::cout << block.size() << ' ' << +block.at(0) << ' ' << +block.at(1) << ' ' << +block.at(3) << '\n';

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
