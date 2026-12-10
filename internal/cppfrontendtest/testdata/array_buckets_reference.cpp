// @koichiro
// @spatial
// @initcheck
#include <cstdint>
#include <iomanip>
#include <iostream>
#include <map>
#include <string>
#include <vector>

static void trace(std::uint64_t value) { std::cout << value << ' '; }
static void bytes(const std::string& value) {
  std::cout << 'h' << std::hex << std::setfill('0');
  for (unsigned char byte : value) std::cout << std::setw(2) << static_cast<unsigned>(byte);
  std::cout << std::dec << ' ';
}

using Values = std::vector<std::int64_t>;
using Groups = std::map<std::int64_t, Values>;
static std::uint64_t encode(const Values& values) {
  std::uint64_t result = 1;
  for (auto value : values) result = result * 64 + static_cast<std::uint64_t>(value);
  return result;
}

static void report(const Values& original, std::int64_t offset) {
  Values accepted, rejected;
  Groups groups;
  for (std::size_t i = 0; i < original.size(); ++i) {
    const auto value = original.at(i);
    const auto key = (value + static_cast<std::int64_t>(i)) % 3;
    (key == offset ? accepted : rejected).push_back(value);
    groups[key].push_back(value);
  }
  trace(encode(accepted));
  trace(encode(rejected));
  trace(groups.size());
  for (std::int64_t key = 0; key < 3; ++key) {
    const auto entry = groups.find(key);
    trace(entry != groups.end());
    trace(encode(entry == groups.end() ? Values{} : entry->second));
  }
}

static std::uint64_t encode_bits(const std::vector<bool>& flags) {
  std::uint64_t result = 1;
  for (bool value : flags) result = result * 2 + value;
  return result;
}

static void special_values() {
  std::map<bool, std::vector<bool>> flags;
  for (bool value : {true, false, false, true}) flags[value].push_back(value);
  trace(encode_bits(flags.at(true)));
  trace(encode_bits(flags.at(false)));
  report({}, 0);
  std::map<std::uint8_t, Values> generic;
  for (std::uint8_t value : {3, 2, 3}) generic[value].push_back(value);
  trace(generic.at(3).size());
  trace(generic.at(2).size());

  const std::string binary("a\0\xff-01234567890123456789", 24);
  std::map<std::string, std::vector<std::string>> by_name;
  for (const auto& item : {binary, std::string("tail"), binary}) by_name[item].push_back(item);
  trace(by_name.size());
  trace(by_name.at(binary).size());
  bytes(by_name.at(binary).at(1));
  using Words = std::vector<std::string>;
  const std::vector<Words> nested{{binary}, {"one", "two"}, {}, {"tail"}};
  std::vector<Words> accepted, rejected;
  for (const auto& words : nested) (words.size() == 1 ? accepted : rejected).push_back(words);
  bytes(accepted.at(0).at(0));
  bytes(accepted.at(1).at(0));
  bytes(rejected.at(0).at(1));
  trace(rejected.at(1).size());
  bytes(nested.at(0).at(0));
}

static void borrowed() {
  int prev = 1;
  Groups groups;
  for (int value : {2, 3, 2, 3}) {
    groups[prev].push_back(value);
    prev = value;
  }
  for (int key : {1, 2, 3}) trace(encode(groups.at(key)));
  trace(prev);
}

static void effects() {
  trace(70);
  const Values input{4, 2, 7};
  trace(80);
  Values accepted, rejected;
  for (std::size_t i = 0; i < input.size(); ++i) {
    const auto value = input.at(i);
    trace(100 + i * 10 + value);
    (value % 2 == 0 ? accepted : rejected).push_back(value);
  }
  trace(encode(accepted));
  trace(encode(rejected));
  trace(70);
  Groups discarded;
  for (std::size_t i = 0; i < input.size(); ++i) {
    const auto value = input.at(i);
    trace(200 + i * 10 + value);
    discarded[(value + static_cast<std::int64_t>(i)) % 3].push_back(value);
  }
}

int main() {
  for (std::int64_t a = 0; a < 8; ++a) {
    for (std::int64_t b = 0; b < 8; ++b) {
      const Values input{a, b, b + 2, a + 1};
      report(input, (a + b) % 3);
      report(input, (a + b) % 3);
      trace(encode(input));
    }
  }
  special_values();
  borrowed();
  effects();
  std::cout << 42 << '\n';
}
