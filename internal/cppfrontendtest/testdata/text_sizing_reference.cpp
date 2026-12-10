// @koichiro
// @spatial
// @initcheck
#include <algorithm>
#include <array>
#include <cstdint>
#include <iomanip>
#include <iostream>
#include <limits>
#include <string>

struct Sized {
  bool ok = false;
  std::string text;
};

static void trace(std::uint64_t value) { std::cout << value << ' '; }

static void report(const Sized& value) {
  trace(value.ok);
  trace(value.text.size());
  std::cout << 'h' << std::hex << std::setfill('0');
  for (unsigned char byte : value.text) std::cout << std::setw(2) << static_cast<unsigned>(byte);
  std::cout << std::dec << ' ';
}

static Sized repeat(const std::string& input, std::int64_t count, std::int64_t limit) {
  if (count < 0 || limit < 0) return {};
  if (input.empty()) return {true, {}};
  const auto length = static_cast<std::int64_t>(input.size());
  if (count > limit / length) return {};
  std::string repeated;
  for (std::int64_t i = 0; i < count; ++i) repeated += input;
  return {true, repeated};
}

static Sized pad(const std::string& input, std::int64_t width, const std::string& pattern,
                 std::int64_t limit, bool left) {
  if (width < 0 || limit < 0) return {};
  const auto length = static_cast<std::int64_t>(input.size());
  const auto result_size = std::max(width, length);
  if (result_size > limit) return {};
  const auto missing = result_size - length;
  if (missing > 0 && pattern.empty()) return {};
  std::string bytes;
  for (std::int64_t i = 0; i < missing; ++i)
    bytes.push_back(pattern.at(static_cast<std::size_t>(i) % pattern.size()));
  return {true, left ? bytes + input : input + bytes};
}

static std::string source() { trace(1); return "X\xff"; }
static std::int64_t size(std::uint64_t marker, std::int64_t value) { trace(marker); return value; }
static std::string pattern() { trace(3); return std::string("\0p", 2); }

int main() {
  constexpr auto minimum = std::numeric_limits<std::int64_t>::min();
  constexpr auto maximum = std::numeric_limits<std::int64_t>::max();
  const std::array<std::string, 4> values{"", "x", std::string("a\0\xff", 3), "long byte string 01234567890123456789"};
  const std::array<std::string, 4> patterns{"", " ", "ab", std::string("A\0\xff", 3)};
  const std::array<std::int64_t, 10> sizes{minimum, -1, 0, 1, 2, 3, 8, 16, 40, maximum};
  const std::array<std::int64_t, 8> limits{minimum, -1, 0, 1, 5, 16, 40, 64};
  for (const auto& input : values) {
    for (const auto& fill : patterns) {
      for (const auto width : sizes) {
        for (const auto limit : limits) {
          report(repeat(input, width, limit));
          report(pad(input, width, fill, limit, true));
          report(pad(input, width, fill, limit, false));
        }
      }
    }
  }
  report(repeat("abcd", INT64_C(4611686018427387904), maximum));
  report(repeat("", maximum, maximum));
  const auto text = source();
  const auto width = size(2, 10);
  const auto fill = pattern();
  const auto budget = size(4, 1);
  report(pad(text, width, fill, budget, false));
  const auto discarded = source();
  const auto count = size(5, 2);
  const auto limit = size(6, 4);
  static_cast<void>(repeat(discarded, count, limit));
  report(pad("a", 3, "z", 3, false));
  std::cout << "42\n";
}
