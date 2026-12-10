// @koichiro
#include <array>
#include <cstdint>
#include <iostream>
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
      const auto chunk = take(value);
      chosen.insert(chosen.end(), chunk.begin(), chunk.end());
    } else {
      const auto chunk = load(value);
      chosen.insert(chosen.end(), chunk.begin(), chunk.end());
    }
  }
  std::cout << chosen.size() << ' ' << +chosen.at(0) << ' ' << +chosen.at(1) << ' ' << +chosen.at(4) << '\n';

  const std::array<U8, 1> saved{9};
  std::vector<U8> same, nested;
  for (std::size_t i = 0; i < input.size(); ++i) {
    const auto value = input.at(i);
    if (i == 0) same.push_back(saved.at(0));
    else same.push_back(value == 1 ? U8{42} : U8{43});
    if (value == 1) nested.push_back(saved.at(0));
    if (value == 2) nested.insert(nested.end(), {42, 43});
  }
  std::cout << same.size() << ' ' << +same.at(0) << ' ' << +same.at(1) << ' ' << +same.at(2) << '\n';
  std::cout << nested.size() << ' ' << +nested.at(0) << ' ' << +nested.at(1) << ' ' << +nested.at(2) << '\n';

  const std::string word = "captured string with independent storage";
  std::vector<std::string> spread;
  for (const auto value : input) {
    if (value == 1) spread.push_back("prefix");
    spread.push_back(word);
    if (value != 1) spread.push_back("suffix");
  }
  std::cout << spread.size() << ' ' << spread.at(0) << ' ' << spread.at(2) << ' ' << spread.at(5) << '\n';

  const std::array<I64, 0> empty{};
  std::vector<U8> none, many;
  for (const auto value : empty) {
    const auto chunk = take(value);
    none.insert(none.end(), chunk.begin(), chunk.end());
  }
  std::array<I64, 2049> repeated{};
  repeated.fill(1);
  for (const auto value : repeated) {
    if (value == 1) many.insert(many.end(), {1, 2});
    else many.insert(many.end(), {3, 4});
  }
  std::cout << none.size() << ' ' << many.size() << ' ' << +many.at(4097) << '\n';
}
