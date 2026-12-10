// @koichiro
// @spatial
// @initcheck
#include <cstdint>
#include <iomanip>
#include <iostream>
#include <limits>
#include <numeric>
#include <string>
#include <type_traits>
#include <vector>

static void number(std::uint64_t value) { std::cout << value << ' '; }

static void bytes(const std::string& value) {
  std::cout << 'h' << std::hex << std::setfill('0');
  for (unsigned char byte : value) std::cout << std::setw(2) << static_cast<unsigned>(byte);
  std::cout << std::dec << ' ';
}

template<class I> static bool within(I value, std::size_t maximum) {
  if constexpr (std::is_signed_v<I>)
    if (value < 0) return false;
  return static_cast<std::uint64_t>(value) <= maximum;
}

template<class T> struct Result {
  bool ok;
  std::vector<T> value;
  std::vector<T> rest;
};

template<class T, class S, class C>
static Result<T> cut(const std::vector<T>& input, S start, C count) {
  if (!within(start, input.size())) return {false, {}, input};
  const auto begin = static_cast<std::size_t>(start);
  if (!within(count, input.size() - begin)) return {false, {}, input};
  const auto end = begin + static_cast<std::size_t>(count);
  Result<T> out{true, {}, {}};
  for (std::size_t i = 0; i < input.size(); ++i) {
    if (i >= begin && i < end) out.value.push_back(input.at(i));
    else out.rest.push_back(input.at(i));
  }
  return out;
}

using Numbers = std::vector<std::int64_t>;
static std::uint64_t encode_values(const Numbers& values) {
  return std::accumulate(values.begin(), values.end(), std::uint64_t{0},
                         [](std::uint64_t code, std::int64_t value) {
                           return code * 64 + static_cast<std::uint64_t>(value);
                         });
}

static void evaluate(std::int64_t start, std::int64_t count) {
  const Numbers original{10, 20, 30, 40};
  const auto part = cut(original, start, count);
  number(part.ok);
  number(part.value.size());
  number(part.rest.size());
  number(encode_values(part.value));
  number(encode_values(part.rest));
  number(part.ok);
  number(part.rest.size());
  number(encode_values(part.rest));
  number(encode_values(original));
}

static void values() {
  const std::vector<bool> bits{true, false, true, false};
  const auto flags = cut(bits, std::uint8_t{1}, std::int16_t{2});
  number(flags.ok);
  number(flags.value.size());
  for (bool flag : flags.value) number(flag);
  number(flags.rest.size());
  for (bool flag : flags.rest) number(flag);

  const std::string text("old\0\xff-01234567890123456789", 26);
  const std::vector<std::vector<std::string>> words{{text}, {"tail"}};
  const auto part = cut(words, std::uint16_t{0}, std::uint32_t{1});
  number(part.ok);
  bytes(part.value.at(0).at(0));
  bytes(words.at(0).at(0));
  bytes(part.rest.at(0).at(0));

  const auto empty = cut(Numbers{}, 0, 0);
  number(empty.ok);
  number(empty.value.size());
  number(empty.rest.size());
  number(cut(bits, 4, 0).ok);
  number(cut(bits, 4, std::numeric_limits<std::uint64_t>::max()).ok);
  number(cut(bits, std::numeric_limits<std::uint64_t>::max(), 0).ok);

  Numbers self{10, 20, 30, 40};
  self = cut(self, 1, 2).rest;
  number(self.size());
  number(encode_values(self));
  self = cut(self, 0, 1).rest;
  number(encode_values(self));
}

static Numbers source() { number(70); return {42, 7}; }
static std::int64_t start_arg(std::int64_t start) { number(80); return start; }
static std::int64_t count_arg(std::int64_t count) { number(90); return count; }

static Result<std::int64_t> observe(std::int64_t start, std::int64_t count) {
  const auto receiver = source();
  const auto start_position = start_arg(start);
  const auto range_length = count_arg(count);
  return cut(receiver, start_position, range_length);
}

int main() {
  for (std::int64_t start = -8; start <= 8; ++start)
    for (std::int64_t count = -8; count <= 8; ++count) evaluate(start, count);
  evaluate(std::numeric_limits<std::int64_t>::min(), 0);
  evaluate(std::numeric_limits<std::int64_t>::max(), 0);
  evaluate(0, std::numeric_limits<std::int64_t>::min());
  evaluate(0, std::numeric_limits<std::int64_t>::max());
  values();
  const auto hit = observe(1, 1);
  number(hit.ok);
  number(encode_values(hit.value));
  const auto miss = observe(0, -1);
  number(miss.ok);
  number(miss.rest.size());
  static_cast<void>(observe(3, 0));
  std::cout << 42 << '\n';
}
