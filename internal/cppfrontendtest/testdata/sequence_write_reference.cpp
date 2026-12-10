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

static void trace(std::uint64_t value) { std::cout << value << ' '; }

template<class Range, class Index, class Value>
static std::pair<bool, Range> replace(Range input, Index index, const Value& value, bool relative) {
  const auto length = input.size();
  std::uint64_t offset;
  if constexpr (std::is_signed_v<Index>) {
    auto position = static_cast<std::int64_t>(index);
    if (relative && position < 0) position += static_cast<std::int64_t>(length);
    if (position < 0) return {false, input};
    offset = static_cast<std::uint64_t>(position);
  } else {
    offset = index;
  }
  if (offset >= length) return {false, input};
  input.at(static_cast<std::size_t>(offset)) = value;
  return {true, input};
}

template<class Range> static void report(const std::pair<bool, Range>& edited) {
  trace(edited.first);
  for (const auto item : edited.second) trace(static_cast<std::uint64_t>(item));
}

static void report_text(const std::pair<bool, std::string>& edited) {
  trace(edited.first);
  std::cout << 'h' << std::hex << std::setfill('0');
  for (unsigned char byte : edited.second) std::cout << std::setw(2) << static_cast<unsigned>(byte);
  std::cout << std::dec << ' ';
}

static void evaluate(std::int64_t index) {
  const std::array<std::int64_t, 3> fixed{7, 0, 8};
  const std::vector<bool> flags{true, false, true};
  const std::string input("A\0\xff", 3);
  report(replace(fixed, index, 42, true));
  report(replace(flags, index, false, true));
  report_text(replace(input, index, static_cast<char>(128), true));
  report_text(replace(input, index, static_cast<char>(128), false));
}

static void widths() {
  const std::array<std::int64_t, 3> fixed{7, 0, 8};
  report(replace(fixed, std::int8_t{-2}, 42, true));
  report(replace(fixed, std::int16_t{-1}, 42, true));
  report(replace(fixed, std::int32_t{0}, 42, true));
  report(replace(fixed, std::int64_t{1}, 42, true));
  report(replace(fixed, std::uint8_t{0}, 42, true));
  report(replace(fixed, std::uint16_t{1}, 42, true));
  report(replace(fixed, std::uint32_t{3}, 42, true));
  report(replace(fixed, std::numeric_limits<std::uint64_t>::max(), 42, true));
}

static void ownership() {
  const std::vector<std::vector<std::string>> rows{{"owned data 01234567890123456789"}, {"tail"}};
  const std::vector<std::string> replacement{"replacement 01234567890123456789"};
  const auto edited = replace(rows, -1, replacement, true);
  auto changed = edited.second.front();
  changed.front() = "new";
  trace(edited.first);
  trace(changed.front().size());
  trace(rows.front().front().size());
  trace(edited.second.back().front().size());
}

static std::string source() { trace(1); return std::string("A\0\xff", 3); }
static std::int64_t position(std::int64_t index) { trace(2); return index; }
static char substitute() { trace(3); return static_cast<char>(255); }

static std::pair<bool, std::string> observe(std::int64_t index, bool relative) {
  const auto input = source();
  const auto selected = position(index);
  const auto value = substitute();
  return replace(input, selected, value, relative);
}

int main() {
  for (std::int64_t index = -256; index < 256; ++index) evaluate(index);
  evaluate(std::numeric_limits<std::int64_t>::min());
  evaluate(std::numeric_limits<std::int64_t>::max());
  widths();
  ownership();
  const auto empty = replace(std::array<std::int64_t, 0>{}, -1, 42, true);
  trace(empty.first);
  trace(empty.second.size());
  report_text(replace(std::string{}, 0, '\0', false));
  report_text(observe(-2, true));
  static_cast<void>(observe(-2, false));
  report_text(observe(0, false));
  std::cout << "42\n";
}
