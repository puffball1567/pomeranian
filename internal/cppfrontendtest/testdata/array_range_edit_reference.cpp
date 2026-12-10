// @koichiro
// @spatial
// @initcheck
#include <algorithm>
#include <array>
#include <cstdint>
#include <iostream>
#include <limits>
#include <string>
#include <vector>

static void trace(std::uint64_t value) { std::cout << value << ' '; }

static std::size_t clip(std::size_t length, std::int64_t position) {
  const auto size = static_cast<std::int64_t>(length);
  if (position < 0) position += size;
  return static_cast<std::size_t>(std::clamp(position, std::int64_t{0}, size));
}

template<class Range, class Value>
static Range fill_range(Range result, const Value& value, std::int64_t start, std::int64_t end) {
  const auto first = clip(result.size(), start);
  const auto last = clip(result.size(), end);
  if (last > first) std::fill_n(result.begin() + first, last - first, value);
  return result;
}

template<class Range>
static Range copy_range(const Range& input, std::int64_t target, std::int64_t start, std::int64_t end) {
  auto result = input;
  const auto first = clip(input.size(), start);
  const auto last = clip(input.size(), end);
  const auto destination = clip(input.size(), target);
  if (last > first && destination < input.size()) {
    const auto count = std::min(last - first, input.size() - destination);
    std::copy_n(input.begin() + first, count, result.begin() + destination);
  }
  return result;
}

template<class Range> static void trace_range(const Range& values) {
  for (const auto value : values) trace(static_cast<std::uint64_t>(value));
}

static void evaluate(std::int64_t target, std::int64_t start, std::int64_t end) {
  const std::array<std::uint8_t, 6> fixed{1, 2, 3, 4, 5, 6};
  const std::vector<std::int32_t> values{1, 2, 3, 4, 5, 6};
  trace_range(fill_range(fixed, std::uint8_t{99}, start, end));
  trace_range(copy_range(fixed, target, start, end));
  trace_range(fill_range(values, std::int32_t{99}, start, end));
  trace_range(copy_range(values, target, start, end));
}

static void ownership() {
  const std::vector<std::string> words{"owned bytes 01234567890123456789", "original"};
  const std::vector<std::vector<std::string>> rows{words, {"empty"}};
  const std::vector<std::string> replacement{"replacement 01234567890123456789"};
  const auto filled = fill_range(rows, replacement, -1, 2);
  const auto copied = copy_range(filled, 0, 1, 2);
  auto changed = copied.at(0);
  changed.at(0) = "new";
  trace(changed.at(0).size());
  trace(rows.at(0).at(0).size());
  trace(filled.at(0).at(0).size());
  trace(copied.at(0).at(0).size());
  const std::vector<bool> flags{true, false, true};
  trace_range(fill_range(copy_range(flags, 1, 0, 2), false, 2, 3));
  trace(copy_range(fill_range(std::array<std::int64_t, 0>{}, 42, 0, 0), 0, 0, 0).size());
}

static std::array<std::int64_t, 3> source() { trace(1); return {8, 14, 20}; }
static std::int64_t mark(std::uint64_t digit, std::int64_t value) { trace(digit); return value; }

int main() {
  const std::array<std::int64_t, 11> positions{
      std::numeric_limits<std::int64_t>::min(), -8, -6, -3, -1, 0, 1, 3, 6, 8,
      std::numeric_limits<std::int64_t>::max()};
  for (const auto target : positions)
    for (const auto start : positions)
      for (const auto end : positions) evaluate(target, start, end);
  ownership();
  const auto filled_input = source();
  const auto value = mark(2, 42);
  const auto fill_start = mark(3, 5);
  const auto fill_end = mark(4, 1);
  trace(static_cast<std::uint64_t>(fill_range(filled_input, value, fill_start, fill_end).at(0)));
  const auto copied_input = source();
  const auto target = mark(5, 2);
  const auto start = mark(6, 1);
  const auto end = mark(7, 3);
  static_cast<void>(copy_range(copied_input, target, start, end));
  trace(static_cast<std::uint64_t>(fill_range(std::vector<std::int64_t>{3, 7}, 42, 0, 2).at(1)));
  std::cout << "42\n";
}
