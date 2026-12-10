// @koichiro
#include <cstdint>
#include <cstdio>

static std::int64_t atLeast(std::int64_t value = 12) noexcept {
  return value;
}

static std::int64_t sum(std::uint16_t first, std::uint16_t second, std::uint16_t third) noexcept {
  return static_cast<std::int64_t>(first) + second + third;
}

static std::int64_t width(std::int64_t start, std::int64_t end) noexcept {
  return start <= end ? end - start : 0;
}

static std::int64_t step(std::int64_t& trace, std::int64_t digit) noexcept {
  trace = trace * 10 + digit;
  return digit;
}

int main() {
  std::int64_t trace = 0;
  const auto first = step(trace, 1);
  const auto second = step(trace, 2);
  const auto omitted = 5 + 5 + first + second;
  const auto explicitArguments = 4 + 4 + 7 + 8;
  const bool ok = atLeast() == 12 && atLeast(11) == 11 &&
      sum(7, 7, 7) == 21 && sum(8, 8, 8) == 24 && sum(9, 9, 1) == 19 &&
      width(2, 9) == 7 && width(9, 2) == 0 && width(2, 6) == 4 &&
      sum(6, 6, 0) == 12 && sum(10, 10, 0) == 20 &&
      omitted == 13 && explicitArguments == 23 && trace == 12;
  return std::printf("%d\n", ok ? 42 : 0) < 0 ? 1 : 0;
}

// @spatial
// @initcheck
// @koichiro
