// @koichiro
// @spatial
// @initcheck
#include <cstdint>
#include <iomanip>
#include <iostream>
#include <limits>
#include <string>
#include <utility>
#include <vector>

static void trace(std::uint64_t value) { std::cout << value << ' '; }
static void bytes(const std::string& value) {
  std::cout << 'h' << std::hex << std::setfill('0');
  for (unsigned char byte : value) std::cout << std::setw(2) << static_cast<unsigned>(byte);
  std::cout << std::dec << ' ';
}

template<class T> struct Segments {
  bool ok;
  std::vector<std::vector<T>> rows;
};

template<class T, class W>
static Segments<T> chunks(const std::vector<T>& values, W width) {
  if (width <= 0) return {false, {}};
  Segments<T> out{true, {}};
  for (const auto& value : values) {
    if (out.rows.empty() || out.rows.back().size() == static_cast<std::uint64_t>(width))
      out.rows.emplace_back();
    out.rows.back().push_back(value);
  }
  return out;
}

template<class T, class W, class S>
static Segments<T> windows(const std::vector<T>& values, W width, S step) {
  if (width <= 0 || step <= 0) return {false, {}};
  Segments<T> out{true, {}};
  for (std::size_t i = 0; i < values.size(); ++i) {
    if (i % static_cast<std::uint64_t>(step) != 0 ||
        static_cast<std::uint64_t>(width) > values.size() - i) continue;
    std::vector<T> row;
    for (std::size_t j = 0; j < static_cast<std::size_t>(width); ++j)
      row.push_back(values.at(i + j));
    out.rows.push_back(std::move(row));
  }
  return out;
}

using Numbers = std::vector<std::int64_t>;
static void report(const Segments<std::int64_t>& value) {
  trace(value.ok);
  trace(value.rows.size());
  for (const auto& row : value.rows) {
    std::uint64_t encoded = 1;
    for (auto number : row) encoded = encoded * 64 + static_cast<std::uint64_t>(number);
    trace(encoded);
  }
}

static void matrix() {
  Numbers values;
  for (std::int64_t size = 0; size <= 5; ++size) {
    for (std::int64_t width = -2; width <= 8; ++width) {
      for (std::int64_t step = -2; step <= 8; ++step) {
        report(chunks(values, width));
        report(windows(values, width, step));
      }
    }
    values.push_back(10 + size);
  }
}

static void values() {
  const Numbers fixed{1, 2, 3, 5, 8};
  const auto widest = std::numeric_limits<std::uint64_t>::max();
  const auto minimum = std::numeric_limits<std::int64_t>::min();
  const auto maximum = std::numeric_limits<std::int64_t>::max();
  report(chunks(fixed, std::uint8_t{2}));
  report(windows(fixed, std::int16_t{3}, 1));
  report(windows(fixed, std::uint16_t{2}, std::int32_t{3}));
  report(chunks(fixed, widest));
  report(windows(fixed, widest, std::uint8_t{1}));
  report(windows(fixed, 2, widest));
  report(chunks(fixed, minimum));
  report(windows(fixed, 1, minimum));
  report(windows(fixed, maximum, 1));
  report(windows(fixed, 1, maximum));
  report(chunks(Numbers{}, std::uint32_t{2}));
}

static void booleans() {
  const std::vector<bool> input{true, false, false, true, true};
  const auto bits = chunks(input, 2);
  trace(bits.ok);
  for (const auto& row : bits.rows) {
    trace(row.size());
    for (bool bit : row) trace(bit);
  }
  const auto overlapping = windows(input, 3, 2);
  trace(overlapping.ok);
  for (const auto& row : overlapping.rows)
    for (bool bit : row) trace(bit);
}

static void strings() {
  const std::string binary("raw\0\xff-01234567890123456789", 26);
  const std::vector<std::string> words{binary, "middle", "tail"};
  const auto rows = windows(words, 2, 1);
  auto altered = rows.rows.at(0);
  altered.at(1) = "new";
  bytes(altered.at(1));
  bytes(rows.rows.at(0).at(1));
  bytes(rows.rows.at(1).at(0));
  bytes(words.at(0));
  const auto nested = chunks(std::vector<std::vector<std::string>>{{binary}, {}, {"last"}}, 2);
  trace(nested.ok);
  bytes(nested.rows.at(0).at(0).at(0));
  trace(nested.rows.at(0).at(1).size());
  bytes(nested.rows.at(1).at(0).at(0));
}

static Numbers input() { trace(70); return {42, 1, 2}; }
static std::int64_t width(std::int64_t value) { trace(80); return value; }
static std::uint32_t step(std::uint32_t value) { trace(90); return value; }

static void effects() {
  const auto first = input();
  const auto invalid_width = width(-1);
  const auto invalid_step = step(0);
  report(windows(first, invalid_width, invalid_step));
  const auto second = input();
  report(chunks(second, width(2)));
  const auto third = input();
  const auto fixed_width = width(2);
  static_cast<void>(windows(third, fixed_width, step(2)));
}

int main() {
  matrix();
  values();
  booleans();
  strings();
  effects();
  std::cout << 42 << '\n';
}
