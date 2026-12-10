// @koichiro
// @spatial
// @initcheck
#include <cstdint>
#include <iomanip>
#include <initializer_list>
#include <iostream>
#include <limits>
#include <string>
#include <type_traits>
#include <utility>
#include <vector>

static void number(std::uint64_t value) { std::cout << value << ' '; }

static void bytes(const std::string& value) {
  std::cout << 'h' << std::hex << std::setfill('0');
  for (unsigned char byte : value) std::cout << std::setw(2) << static_cast<unsigned>(byte);
  std::cout << std::dec << ' ';
}

template<class T, class Index>
static std::pair<bool, std::vector<T>> insert(const std::vector<T>& before, Index index,
                                              std::initializer_list<T> items) {
  if constexpr (std::is_signed_v<Index>)
    if (index < 0) return {false, before};
  const auto position = static_cast<std::uint64_t>(index);
  if (position > before.size()) return {false, before};
  std::vector<T> after;
  for (std::size_t i = 0; i < position; ++i) after.push_back(before.at(i));
  for (const auto& item : items) after.push_back(item);
  for (auto i = static_cast<std::size_t>(position); i < before.size(); ++i) after.push_back(before.at(i));
  return {true, after};
}

using Numbers = std::vector<std::int64_t>;

static void evaluate(std::int64_t index) {
  const Numbers old{10, 0, 20};
  const auto [ok, changed] = insert(old, index, {std::int64_t{42}, std::int64_t{43}});
  number(ok);
  number(changed.size());
  for (std::size_t i = 0; i < 5; ++i)
    number(i < changed.size() ? changed.at(i) : 99);
  number(old.size());
  number(old.at(1));
}

static void widths() {
  const Numbers input{1, 2};
  const std::initializer_list<std::int64_t> item{7};
  number(insert(input, std::int8_t{0}, item).first);
  number(insert(input, std::numeric_limits<std::int16_t>::min(), item).first);
  number(insert(input, std::int32_t{1}, item).first);
  number(insert(input, std::int64_t{2}, item).first);
  number(insert(input, std::uint8_t{2}, item).first);
  number(insert(input, std::uint16_t{3}, item).first);
  number(insert(input, std::uint32_t{1}, item).first);
  number(insert(input, std::numeric_limits<std::uint64_t>::max(), item).first);
}

static void values() {
  const std::vector<bool> bits{true, false};
  const auto flags = insert(bits, 1, {false, true});
  number(flags.first);
  number(flags.second.size());
  for (bool flag : flags.second) number(flag);

  const std::vector<std::vector<std::string>> words{{"old-01234567890123456789"}};
  const std::string payload("new\0\xff-01234567890123456789", 26);
  const auto changed = insert(words, 0, {{payload}, {}});
  number(changed.first);
  number(changed.second.size());
  bytes(changed.second.at(0).at(0));
  bytes(words.at(0).at(0));
  const auto empty = insert(Numbers{}, 0, {std::int64_t{42}});
  number(empty.first);
  number(empty.second.at(0));
  Numbers self{40, 2};
  self = insert(self, 1, {std::int64_t{0}}).second;
  number(self.size());
  number(self.at(0) + self.back());
}

static Numbers source() { number(70); return {42}; }
static std::int64_t index_arg(std::int64_t i) { number(80); return i; }
static std::int64_t item(std::uint64_t mark, std::int64_t value) { number(mark); return value; }

static std::pair<bool, Numbers> observe(std::int64_t index) {
  const auto receiver = source();
  const auto position = index_arg(index);
  const auto first = item(91, 7);
  const auto second = item(92, 8);
  return insert(receiver, position, {first, second});
}

int main() {
  for (std::int64_t index = -64; index <= 64; ++index) evaluate(index);
  evaluate(std::numeric_limits<std::int64_t>::min());
  evaluate(std::numeric_limits<std::int64_t>::max());
  widths();
  values();
  const auto hit = observe(1);
  number(hit.first);
  number(hit.second.back());
  const auto miss = observe(-1);
  number(miss.first);
  number(miss.second.size());
  static_cast<void>(observe(2));
  std::cout << 42 << '\n';
}
