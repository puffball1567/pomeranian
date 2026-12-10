// @koichiro
// @spatial
// @initcheck
#include <array>
#include <cstdint>
#include <iomanip>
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

template<class T, class Index, class Range>
static std::pair<bool, std::vector<T>> insert(const std::vector<T>& before, Index index,
                                              const Range& items) {
  if constexpr (std::is_signed_v<Index>)
    if (index < 0) return {false, before};
  const auto position = static_cast<std::uint64_t>(index);
  if (position > before.size()) return {false, before};
  std::vector<T> after;
  for (std::size_t i = 0; i < position; ++i) after.push_back(before.at(i));
  for (const auto& item : items) after.push_back(item);
  for (auto i = static_cast<std::size_t>(position); i < before.size(); ++i)
    after.push_back(before.at(i));
  return {true, after};
}

using Numbers = std::vector<std::int64_t>;

static void evaluate(std::int64_t index) {
  const Numbers old{10, 0, 20};
  const std::array<std::int64_t, 2> added{42, 43};
  const auto [ok, changed] = insert(old, index, added);
  number(ok);
  number(changed.size());
  for (std::size_t i = 0; i < 5; ++i) number(i < changed.size() ? changed.at(i) : 99);
  number(old.size());
  number(old.at(1));
}

static void values() {
  const auto flags = insert(std::vector<bool>{true, false}, 1, std::vector<bool>{false, true});
  number(flags.first);
  number(flags.second.size());
  for (bool flag : flags.second) number(flag);

  const std::vector<std::vector<std::string>> words{{"old-01234567890123456789"}};
  const std::string payload("new\0\xff-01234567890123456789", 26);
  const std::array<std::vector<std::string>, 2> inserted{{{payload}, {}}};
  const auto changed = insert(words, 0, inserted);
  number(changed.first);
  number(changed.second.size());
  bytes(changed.second.at(0).at(0));
  bytes(words.at(0).at(0));

  const Numbers empty;
  const auto no_change = insert(empty, 0, empty);
  number(no_change.first);
  number(insert(empty, 1, empty).first);
  number(no_change.second.size());
  number(insert(empty, std::numeric_limits<std::uint64_t>::max(), empty).first);

  Numbers same{40, 2};
  same = insert(same, 1, same).second;
  number(same.size());
  for (auto n : same) number(n);
  Numbers segment;
  for (std::int64_t i = 0; i < 70; ++i) segment.push_back(i);
  const auto more = insert(same, std::uint8_t{4}, segment);
  number(more.first);
  number(more.second.size());
  number(more.second.back());
}

static Numbers source() { number(70); return {42}; }
static std::int64_t index_arg(std::int64_t i) { number(80); return i; }
static Numbers segment() { number(90); return {7, 8}; }

static std::pair<bool, Numbers> observe(std::int64_t index) {
  const auto receiver = source();
  const auto position = index_arg(index);
  const auto items = segment();
  return insert(receiver, position, items);
}

int main() {
  for (std::int64_t index = -64; index <= 64; ++index) evaluate(index);
  evaluate(std::numeric_limits<std::int64_t>::min());
  evaluate(std::numeric_limits<std::int64_t>::max());
  values();
  const auto hit = observe(1);
  number(hit.first);
  number(hit.second.back());
  const auto miss = observe(-1);
  number(miss.first);
  number(miss.second.size());
  static_cast<void>(observe(3));
  std::cout << 42 << '\n';
}
