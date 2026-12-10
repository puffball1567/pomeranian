// @koichiro
// @spatial
// @initcheck
#include <algorithm>
#include <cstdint>
#include <iomanip>
#include <iostream>
#include <string>
#include <vector>

static void trace(std::uint64_t value) { std::cout << value << ' '; }
static void bytes(const std::string& value) {
  std::cout << 'h' << std::hex << std::setfill('0');
  for (unsigned char byte : value) std::cout << std::setw(2) << static_cast<unsigned>(byte);
  std::cout << std::dec << ' ';
}

template<class T>
static bool has(const std::vector<T>& values, const T& value) {
  return std::find(values.begin(), values.end(), value) != values.end();
}

template<class T>
static std::vector<T> unique(const std::vector<T>& input) {
  std::vector<T> result;
  for (T value : input) {
    if (!has(result, value)) result.push_back(value);
  }
  return result;
}

template<class T, class Key>
static std::vector<T> unique_by(const std::vector<T>& input, Key key) {
  std::vector<T> result;
  std::vector<decltype(key(input.at(0), 0))> seen;
  for (std::size_t i = 0; i < input.size(); ++i) {
    const auto value = input.at(i);
    const auto label = key(value, i);
    if (has(seen, label)) continue;
    seen.push_back(label);
    result.push_back(value);
  }
  return result;
}

template<class T>
static std::vector<T> combine(std::vector<T> left, const std::vector<T>& right) {
  for (T value : right) left.push_back(value);
  return unique(left);
}

template<class T>
static std::vector<T> pick(const std::vector<T>& left, const std::vector<T>& right, bool present) {
  std::vector<T> selected;
  for (T value : left) {
    if (has(right, value) == present) selected.push_back(value);
  }
  return unique(selected);
}

using Numbers = std::vector<std::int64_t>;
static std::uint64_t encode(const Numbers& values) {
  std::uint64_t code = 1;
  for (auto n : values) code = code * 64 + static_cast<std::uint64_t>(n);
  return code;
}

static void compare(std::int64_t a, std::int64_t b) {
  const Numbers left{a, a, b, 0, b + 2};
  const Numbers right{b, 0, 7, a + 1, b};
  trace(encode(unique(left)));
  trace(encode(combine(left, right)));
  trace(encode(pick(left, right, true)));
  trace(encode(pick(left, right, false)));
  trace(encode(unique_by(left, [offset = a % 3](auto n, auto index) {
    return (n + static_cast<std::int64_t>(index) + offset) % 3;
  })));
  trace(encode(left));
  trace(encode(right));
}

static void shapes() {
  const Numbers fixed{4, 1, 4, 2};
  const Numbers empty;
  trace(encode(unique(fixed)));
  trace(encode(combine(fixed, {2, 0})));
  trace(encode(pick(fixed, {2, 4}, true)));
  trace(encode(pick(fixed, empty, false)));
  trace(encode(unique(empty)));
  trace(encode(combine(empty, fixed)));
  trace(encode(pick(empty, fixed, false)));
  trace(encode(pick(fixed, empty, true)));
  trace(encode(unique_by(empty, [](auto value, auto) { return value; })));
  const std::vector<std::uint8_t> numbers{2, 9, 2, 1, 9};
  for (auto n : unique_by(numbers, [](auto value, auto) { return value; })) trace(n);
  for (auto n : pick(numbers, {9}, false)) trace(n);
  const std::vector<bool> flags{false, true, false, true};
  const std::vector<bool> fixed_flags{true, true, true};
  for (bool flag : combine(flags, fixed_flags)) trace(flag);
  for (bool flag : pick(flags, fixed_flags, false)) trace(flag);
  for (bool flag : pick(flags, fixed_flags, true)) trace(flag);
}

using Words = std::vector<std::string>;
static void report_words(const Words& values) {
  trace(values.size());
  for (const auto& value : values) bytes(value);
}

static void strings() {
  const std::string a("a\0\xff-01234567890123456789", 24);
  const std::string b("a\0\x80-01234567890123456789", 24);
  const Words text{a, b, a, "", b};
  const Words right{b, b, "tail", ""};
  report_words(unique(text));
  report_words(combine(text, right));
  report_words(pick(text, right, true));
  report_words(pick(text, right, false));
  report_words(unique_by(text, [](const auto& word, auto) { return word.size(); }));
  report_words(text);
  const std::vector<Words> rows{{a}, {b}, {}, {"first", "last"}};
  const auto selected = unique_by(rows, [](const auto& row, auto) { return row.size(); });
  trace(selected.size());
  bytes(selected.at(0).at(0));
  trace(selected.at(1).size());
  bytes(selected.at(2).at(1));
}

static void borrowed() {
  std::int64_t prior = 1;
  const auto reduced = unique_by(Numbers{2, 3, 2, 3}, [&prior](auto value, auto) {
    const auto old = prior;
    prior = value;
    return old;
  });
  trace(encode(reduced));
  trace(prior);
}

static Numbers left() { trace(70); return {4, 2, 4, 7}; }
static Numbers right() { trace(80); return {7, 4, 4}; }
static std::int64_t key(std::int64_t value, std::size_t index) {
  trace(100 + index * 10 + value);
  return value;
}
static void effects() {
  const auto first = left();
  const auto second = right();
  trace(encode(pick(first, second, true)));
  const auto values = left();
  trace(90);
  trace(encode(unique_by(values, key)));
  const auto discarded = left();
  trace(90);
  static_cast<void>(unique_by(discarded, key));
}

int main() {
  for (std::int64_t a = 0; a < 8; ++a) {
    for (std::int64_t b = 0; b < 8; ++b) compare(a, b);
  }
  shapes();
  strings();
  borrowed();
  effects();
  std::cout << 42 << '\n';
}
