// @koichiro
// @spatial
// @initcheck
#include <cstdint>
#include <iomanip>
#include <iostream>
#include <limits>
#include <string>
#include <type_traits>
#include <vector>

static void number(std::uint64_t value) { std::cout << value << ' '; }

static void bytes(const std::string& value) {
  std::cout << 'h' << std::hex << std::setfill('0');
  for (unsigned char byte : value) std::cout << std::setw(2) << static_cast<unsigned>(byte);
  std::cout << std::dec << ' ';
}

template<class I> static bool valid(I value, std::size_t limit) {
  if constexpr (std::is_signed_v<I>) {
    if (value < 0) return false;
  }
  return static_cast<std::uint64_t>(value) <= limit;
}

template<class T> struct Edit {
  bool ok;
  std::vector<T> old;
  std::vector<T> result;
};

template<class T, class S, class C>
static Edit<T> replace(const std::vector<T>& values, S start, C count, const std::vector<T>& items) {
  if (!valid(start, values.size())) return {false, {}, values};
  const auto first = static_cast<std::size_t>(start);
  if (!valid(count, values.size() - first)) return {false, {}, values};
  const auto last = first + static_cast<std::size_t>(count);
  Edit<T> edit{true, {}, {}};
  for (std::size_t i = 0; i < first; ++i) edit.result.push_back(values.at(i));
  for (std::size_t i = 0; i < items.size(); ++i) edit.result.push_back(items.at(i));
  for (std::size_t i = first; i < last; ++i) edit.old.push_back(values.at(i));
  for (std::size_t i = last; i < values.size(); ++i) edit.result.push_back(values.at(i));
  return edit;
}

using Numbers = std::vector<std::int64_t>;
static std::uint64_t encode(const Numbers& values) {
  std::uint64_t code = 0;
  for (auto item : values) code = code * 64 + static_cast<std::uint64_t>(item);
  return code;
}

static void evaluate(std::int64_t start, std::int64_t count) {
  const Numbers original{10, 20, 30, 40};
  for (const Numbers& segment : {Numbers{}, Numbers{1, 2}, Numbers{1, 2, 3, 4, 5}}) {
    const auto edit = replace(original, start, count, segment);
    number(edit.ok);
    number(edit.old.size());
    number(encode(edit.old));
    number(edit.result.size());
    number(encode(edit.result));
    number(edit.ok);
    number(edit.result.size());
    number(encode(edit.result));
    number(encode(original));
  }
}

static std::uint64_t bits(const std::vector<bool>& values) {
  std::uint64_t code = 1;
  for (bool flag : values) code = code * 2 + flag;
  return code;
}

static void values() {
  const std::vector<bool> flags{true, false, true, false};
  const auto bigger = replace(flags, std::uint8_t{1}, std::int16_t{2}, {false, true, true});
  const auto same = replace(flags, std::uint16_t{1}, std::uint32_t{3}, {true, false, false});
  number(bigger.ok);
  number(bits(bigger.result));
  number(same.ok);
  number(bits(same.old));
  number(bits(same.result));
  number(bits(flags));
  number(replace(flags, 4, std::numeric_limits<std::uint64_t>::max(), {}).ok);
  number(replace(flags, std::numeric_limits<std::uint64_t>::max(), 0, {}).ok);

  const std::string old("old\0\xff-01234567890123456789", 26);
  const std::string replacement("new\x80-01234567890123456789", 25);
  const std::vector<std::vector<std::string>> words{{old}, {"tail"}};
  const auto swapped = replace(words, 0, 1, {{replacement}});
  number(swapped.ok);
  bytes(swapped.old.at(0).at(0));
  bytes(words.at(0).at(0));
  bytes(swapped.result.at(0).at(0));
  bytes(swapped.result.at(1).at(0));

  const auto empty = replace(Numbers{}, 0, 0, {});
  number(empty.ok);
  number(empty.result.size());
  Numbers self{10, 20, 30, 40};
  self = replace(self, 1, 2, self).result;
  number(encode(self));
  self = replace(self, 0, 2, {8, 7}).result;
  number(encode(self));
  self = replace(self, 2, 2, {}).result;
  number(encode(self));
}

static Edit<std::int64_t> observe(std::int64_t start, std::int64_t count) {
  number(70);
  const Numbers receiver{42, 7};
  number(80);
  number(90);
  number(91);
  const Numbers segment{1, 2, 3};
  return replace(receiver, start, count, segment);
}

int main() {
  for (std::int64_t start = -6; start <= 6; ++start)
    for (std::int64_t count = -6; count <= 6; ++count) evaluate(start, count);
  evaluate(std::numeric_limits<std::int64_t>::min(), 0);
  evaluate(std::numeric_limits<std::int64_t>::max(), 0);
  evaluate(0, std::numeric_limits<std::int64_t>::min());
  evaluate(0, std::numeric_limits<std::int64_t>::max());
  values();
  const auto hit = observe(0, 1);
  number(hit.ok);
  number(encode(hit.old));
  number(encode(hit.result));
  const auto miss = observe(2, 1);
  number(miss.ok);
  number(encode(miss.result));
  static_cast<void>(observe(-1, 0));
  std::cout << 42 << '\n';
}
