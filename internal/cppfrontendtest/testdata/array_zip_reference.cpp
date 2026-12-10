// @koichiro
// @spatial
// @initcheck
#include <algorithm>
#include <cstdint>
#include <iomanip>
#include <iostream>
#include <map>
#include <string>
#include <utility>
#include <vector>

static void trace(std::uint64_t value) { std::cout << value << ' '; }
static void bytes(const std::string& value) {
  std::cout << 'h' << std::hex << std::setfill('0');
  for (unsigned char byte : value) std::cout << std::setw(2) << static_cast<unsigned>(byte);
  std::cout << std::dec << ' ';
}

template<class L, class R>
static std::vector<std::pair<L, R>> join(const std::vector<L>& left, const std::vector<R>& right) {
  std::vector<std::pair<L, R>> pairs;
  const auto n = std::min(left.size(), right.size());
  for (std::size_t i = 0; i < n; ++i) pairs.emplace_back(left.at(i), right.at(i));
  return pairs;
}

template<class L, class R>
static std::pair<std::vector<L>, std::vector<R>> split(const std::vector<std::pair<L, R>>& pairs) {
  std::pair<std::vector<L>, std::vector<R>> out;
  for (const auto& [left, right] : pairs) {
    out.first.push_back(left);
    out.second.push_back(right);
  }
  return out;
}

using Numbers = std::vector<std::int64_t>;
using Flags = std::vector<bool>;
using Pairs = std::vector<std::pair<std::int64_t, bool>>;

static std::uint64_t encode(const Numbers& values) {
  std::uint64_t code = 1;
  for (auto value : values) code = code * 64 + static_cast<std::uint64_t>(value);
  return code;
}

static std::uint64_t bits(const Flags& values) {
  std::uint64_t code = 1;
  for (bool value : values) code = code * 2 + value;
  return code;
}

static void report(const Pairs& pairs) {
  trace(pairs.size());
  for (const auto& [number, flag] : pairs) {
    trace(number);
    trace(flag);
  }
  const auto [left, right] = split(pairs);
  trace(encode(left));
  trace(bits(right));
}

static void matrix() {
  Numbers left;
  for (std::int64_t m = 0; m <= 8; ++m) {
    Flags right;
    for (int n = 0; n <= 8; ++n) {
      const auto pairs = join(left, right);
      report(pairs);
      const bool exact = m == n;
      trace(exact);
      report(exact ? pairs : Pairs{});
      right.push_back(n % 2 == 0);
    }
    left.push_back(m + 1);
  }
}

static void shapes() {
  report(join(Numbers{13, 21, 34}, Flags{false, true, true, false}));
  trace(1);
  report(join(Numbers{7, 10}, Flags{true, false}));
  const auto fixed = split(Pairs{{11, true}, {12, false}});
  trace(encode(fixed.first));
  trace(bits(fixed.second));
  report({});
  trace(1);
  trace(0);
  const auto blank = split(Pairs{});
  trace(encode(blank.first));
  trace(bits(blank.second));
}

static void owning_values() {
  const std::string binary("key\0\xff-01234567890123456789", 26);
  const std::vector<std::string> words{binary, "balanced", "ignored"};
  const std::vector<Numbers> rows{{1, 2}, {3, 4}};
  const auto paired = join(words, rows);
  auto [left, right] = split(paired);
  right.at(0).at(0) = 42;
  bytes(left.at(0));
  bytes(words.at(2));
  trace(encode(right.at(0)));
  trace(encode(rows.at(0)));
  trace(encode(paired.at(0).second));

  std::map<std::string, std::int64_t> dict;
  for (const auto& [key, value] : join(std::vector<std::string>{binary, "short"}, Numbers{7, 9}))
    dict.insert_or_assign(key, value);
  const std::vector<std::pair<std::string, std::int64_t>> snapshot(dict.begin(), dict.end());
  const auto [keys, counts] = split(snapshot);
  std::map<std::string, std::int64_t> again;
  for (const auto& [key, value] : join(keys, counts)) again.insert_or_assign(key, value);
  trace(again.at(binary));
  trace(again.at("short"));
}

static Numbers left() { trace(70); return {1, 2, 3}; }
static Flags right() { trace(80); return {true, false}; }
static void effects() {
  const auto first = left();
  const auto second = right();
  const auto okay = first.size() == second.size();
  trace(okay);
  report(okay ? join(first, second) : Pairs{});
  const auto next_left = left();
  const auto next_right = right();
  const auto columns = split(join(next_left, next_right));
  trace(encode(columns.first));
  trace(bits(columns.second));
  const auto discarded_left = left();
  const auto discarded_right = right();
  static_cast<void>(split(join(discarded_left, discarded_right)));
}

int main() {
  matrix();
  shapes();
  owning_values();
  effects();
  std::cout << 42 << '\n';
}
