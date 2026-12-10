// @koichiro
// @spatial
// @initcheck
#include <array>
#include <cstdint>
#include <iomanip>
#include <iostream>
#include <limits>
#include <map>
#include <string>
#include <vector>

static void number(std::uint64_t value) { std::cout << value << ' '; }
static void bytes(const std::string& value) {
  std::cout << 'h' << std::hex << std::setfill('0');
  for (unsigned char byte : value) std::cout << std::setw(2) << static_cast<unsigned>(byte);
  std::cout << std::dec << ' ';
}

static bool in_range(std::int64_t index, std::size_t length) {
  return index >= 0 && static_cast<std::uint64_t>(index) < length;
}

template<class Range, class Value>
static void edit(Range& range, std::int64_t index, const Value& value, bool relative) {
  if (relative && index < 0) index += static_cast<std::int64_t>(range.size());
  if (in_range(index, range.size())) range.at(static_cast<std::size_t>(index)) = value;
}

static void evaluate(std::int64_t index) {
  std::vector<std::uint64_t> xs{7, 0, 8};
  const auto saved = xs;
  edit(xs, index, 42, true);
  number(xs.at(0));
  edit(xs, index, 55, false);
  number(xs.at(2));
  if (in_range(index, xs.size())) xs.erase(xs.begin() + index);
  number(xs.size());
  if (!xs.empty()) xs.pop_back();
  if (!xs.empty()) xs.erase(xs.begin());
  number(xs.size());
  number(saved.at(0) + saved.at(2));

  std::string text("A\0\xff", 3);
  const auto original_text = text;
  edit(text, index, static_cast<char>(128), true);
  edit(text, index, 'A', false);
  bytes(text);
  bytes(original_text);

  std::array<std::string, 2> fixed{"left-01234567890123456789", "right-01234567890123456789"};
  edit(fixed, index, "changed", false);
  bytes(fixed.at(0));
  bytes(fixed.at(1));

  std::map<std::int64_t, std::string> table{{0, "zero"}, {2, "two"}};
  const auto original_map = table;
  table.erase(index);
  number(table.size());
  number(original_map.contains(index));

  const std::vector<std::string> words{"owned-01234567890123456789", "tail-01234567890123456789"};
  const auto found = in_range(index, words.size());
  number(found);
  bytes(found ? words.at(static_cast<std::size_t>(index)) : std::string{});
  number(words.size() - found);
}

static void observe() {
  std::map<std::int64_t, std::int64_t> table{{0, 7}, {1, 22}, {2, 30}};
  number(table.size());
  table.erase(static_cast<std::int64_t>(table.size()) - 1);
  number(table.size());
  std::string text("AB");
  edit(text, -1, text.at(0), true);
  bytes(text);
  std::vector<bool> flags{true, false};
  const bool first = flags.at(0);
  edit(flags, -1, first, true);
  number(flags.at(1));
}

int main() {
  for (std::int64_t index = -128; index <= 128; ++index) evaluate(index);
  evaluate(std::numeric_limits<std::int64_t>::min());
  evaluate(std::numeric_limits<std::int64_t>::max());
  observe();
  std::cout << 42 << '\n';
}
