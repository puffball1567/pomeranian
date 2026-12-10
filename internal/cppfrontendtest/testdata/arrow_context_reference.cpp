// @koichiro
#include <algorithm>
#include <array>
#include <cstdint>
#include <iostream>

using I64 = std::int64_t;
using U8 = std::uint8_t;
I64 base() { return 40; }
I64 doubled(I64 n) { return n * 2; }
I64 step(I64 n) { return n + 1; }
U8 apply(U8 value, U8 (*callback)(U8)) { return callback(value); }
I64 defaults(I64 (*callback)(I64) = step) { return callback(41); }

template <typename T>
T earlier(T value, T (*callback)(T)) { return callback(value); }

int main() {
  struct Point { I64 x, y; };
  const auto increment = [](U8 x) { return static_cast<U8>(x + 1); };
  const auto literal = [](U8) -> U8 { return 42; };
  const auto offset = base();
  const auto captured = [offset](I64 x) { return offset + x; };
  const auto sum = [](I64 left, I64 right) { return left + right; };
  const auto point = [](Point value) { auto [x, y] = value; return x + y; };
  std::cout << +increment(255) << ' ' << +literal(0) << ' ' << captured(2) << ' '
            << sum(20, 22) << ' ' << point({19, 23}) << '\n';
  const auto clamp = [](U8 x) -> U8 { if (x > 0) return x; return 1; };
  std::cout << +apply(42, clamp) << ' ' << +earlier<U8>(41, increment) << ' '
            << defaults() << ' ' << doubled(21) << '\n';

  const auto fixed = [](I64 value, I64 index) { return value + index; };
  const std::array<I64, 3> values{1, 2, 3};
  std::array<I64, 3> mapped{};
  std::transform(values.begin(), values.end(), mapped.begin(), [offset](I64 x) { return x + offset; });
  std::cout << fixed(40, 0) << ' ' << fixed(41, 1);
  for (const auto value : mapped) if (value >= 42) std::cout << ' ' << value;
  std::cout << '\n';

  I64 total = 0;
  I64 index = 0;
  for (const auto value : mapped) total += value + index++;
  std::array<I64, 3> sorted{1, 3, 2};
  std::sort(sorted.begin(), sorted.end(), [](I64 left, I64 right) { return left > right; });
  std::cout << total;
  for (const auto value : sorted) std::cout << ' ' << value;
  std::cout << '\n';
  for (const auto value : {41, 42}) std::cout << "item " << value << '\n';
}

// @spatial
// @initcheck
