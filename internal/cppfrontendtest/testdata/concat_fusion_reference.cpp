// @koichiro
#include <array>
#include <cstdint>
#include <iostream>
#include <string>
#include <vector>

using I64 = std::int64_t;
using U8 = std::uint8_t;

std::array<I64, 1> fixed_part(I64 value) {
  std::cout << "fixed " << value << '\n';
  return {value};
}

std::vector<std::string> owning_part(I64 value, bool empty) {
  std::cout << "owning " << value << '\n';
  if (empty) return {};
  return {"long-produced-string-0123456789-" + std::to_string(value)};
}

I64 mutate(I64& owner, I64 digit) {
  owner = owner * 10 + digit;
  return owner;
}

int main() {
  const auto first = fixed_part(1);
  const auto second = fixed_part(2);
  const auto third = fixed_part(3);
  const std::array<I64, 3> fixed{first.at(0), second.at(0), third.at(0)};
  std::cout << fixed.size() << ' ' << fixed.at(0) << ' ' << fixed.at(1) << ' ' << fixed.at(2) << '\n';

  const std::array<std::string, 1> head{"long-fixed-prefix-0123456789"};
  const std::vector<std::string> saved{"long-saved-word-0123456789"};
  const auto empty = owning_part(4, true);
  const auto produced = owning_part(5, false);
  std::vector<std::string> words;
  words.insert(words.end(), head.begin(), head.end());
  words.insert(words.end(), saved.begin(), saved.end());
  words.insert(words.end(), empty.begin(), empty.end());
  words.insert(words.end(), produced.begin(), produced.end());
  words.push_back("long-owning-tail-0123456789");
  std::cout << words.size();
  for (const auto& word : words) std::cout << ' ' << word;
  std::cout << ' ' << saved.at(0) << '\n';

  I64 owner = 0;
  const I64 start = mutate(owner, 1);
  const I64 middle = mutate(owner, 2);
  const I64 end = mutate(owner, 3);
  const std::array<I64, 3> states{start, middle, end};
  std::cout << states.size() << ' ' << states.at(0) << ' ' << states.at(1) << ' '
            << states.at(2) << ' ' << owner << '\n';

  std::vector<U8> bytes;
  const std::array<I64, 2> input{0, 1};
  for (const auto value : input) bytes.insert(bytes.end(), {10, 9, static_cast<U8>(value == 0 ? 11 : 12)});
  std::cout << bytes.size();
  for (const auto value : bytes) std::cout << ' ' << +value;
  std::cout << '\n';
}
