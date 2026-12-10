// @koichiro
#include <array>
#include <cstdint>
#include <iostream>
#include <string>
#include <vector>

using I64 = std::int64_t;
using U8 = std::uint8_t;
using Step = I64 (*)(I64);

I64 base_value() { return 40; }
I64 trace(const char* label, I64 value) { std::cout << label << '\n'; return value; }
void note(I64 value) { std::cout << "optional " << value << '\n'; }

template <typename T>
T identity(T value) { return [](T x) { return x; }(value); }

int main() {
  std::cout << [](I64 x) { return x + 1; }(41) << '\n';
  const auto base = base_value();
  const auto sum = [base](I64 increment) { return base + increment; }(2);
  const auto wrapped = [](U8 left, U8 right) { return static_cast<U8>(left + right); }(255, 2);
  struct Point { I64 left, right; };
  const auto point = [](Point value) { const auto [left, right] = value; return left + right; }({19, 23});
  std::cout << sum << ' ' << +wrapped << ' ' << point << '\n';

  const auto callback = [](Step step, I64 value) { return step(value); }([](I64 x) { return x + 1; }, 41);
  const auto nested = [](I64 value) { const auto saved = value; return [saved](I64 x) { return saved + x; }(2); }(40);
  std::cout << callback << ' ' << nested << ' ' << +identity(U8{42}) << '\n';

  const auto count = [](I64 head, const std::vector<I64>& tail) { return head + static_cast<I64>(tail.size()); };
  const std::array<I64, 2> fixed{10, 20};
  const auto spread = count(40, {fixed.begin(), fixed.end()});
  std::cout << spread << ' ' << count(42, {}) << ' ' << count(42, {}) << '\n';

  const std::string label = "captured text with independent storage";
  std::cout << [&label](const std::string& suffix) { return label + suffix; }("!") << '\n';
  const auto left = trace("left", 20);
  const auto right = trace("right", 22);
  const auto effect = [](I64 a, I64 b) {
    std::cout << "body " << a + b << '\n';
    return a + b;
  }(left, right);
  std::cout << effect << '\n';
  [](I64 value) { note(value); }(trace("optional-arg", 42));
}

// @spatial
// @initcheck
