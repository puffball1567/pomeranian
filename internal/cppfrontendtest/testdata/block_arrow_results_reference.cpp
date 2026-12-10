// @koichiro
#include <array>
#include <cstdint>
#include <iostream>
#include <string>
#include <vector>

std::int64_t default_mapper(std::int64_t value) { return value == 0 ? 42 : value; }
std::int64_t apply(std::int64_t (*mapper)(std::int64_t) = default_mapper) { return mapper(0); }
std::int64_t base() { return 40; }

template <typename T>
T generic(T first, T second, bool keep) {
  const auto choose = [keep](T a, T b) {
    if (keep) return a;
    return b;
  };
  return choose(first, second);
}

int main() {
  const auto offset = base();
  const auto choose = [offset](std::int64_t value) {
    const auto next = offset + value;
    if (value < 0) {
      if (value < -2) return next - 1;
      return next;
    }
    return next + 1;
  };
  std::cout << choose(-3) << ' ' << choose(-1) << ' ' << choose(1) << '\n';

  const auto collect = [](std::array<std::int64_t, 3> values) {
    std::int64_t total = 0;
    for (auto value : values) {
      if (value >= 40) return value;
      total += value;
    }
    return total;
  };
  std::cout << collect({10, 42, 2}) << ' ' << collect({10, 12, 20}) << '\n';

  const auto classify = [](std::int64_t value) {
    switch (value) {
      case 0: return 11;
      case 1:
      case 2: return 22;
      default: return 33;
    }
  };
  std::cout << classify(0) << ' ' << classify(1) << ' ' << classify(5) << '\n';

  struct Pair { std::int64_t left, right; };
  const auto record = [](Pair value) { const auto [left, right] = value; return left + right; };
  const auto pair = [](std::array<std::int64_t, 2> value) { const auto [left, right] = value; return left + right; };
  std::cout << record({19, 23}) << ' ' << pair({20, 22}) << ' ' << apply() << '\n';
  std::cout << +generic(std::uint8_t{42}, std::uint8_t{41}, true) << ' '
            << +generic(std::uint8_t{41}, std::uint8_t{42}, false) << '\n';

  struct Message { std::string text; };
  const auto message = [](bool flag, const std::string& value) {
    if (flag) return Message{value + " with independent storage"};
    return Message{"fallback"};
  };
  std::cout << message(true, "block result").text << ' ' << message(false, "unused").text << '\n';

  const auto silent = [] {};
  silent();
  const auto announce = [](std::int64_t value) {
    if (value < 0) return;
    const auto increment = [](std::int64_t input) { return input + 1; };
    std::cout << "void " << increment(value) << '\n';
  };
  announce(-1);
  announce(41);
  const auto callback = [](std::int64_t value) { return value + 1; };
  const std::vector<std::int64_t> values{41, 42};
  std::vector<std::int64_t> mapped;
  for (const auto value : values) mapped.push_back(callback(value));
  std::cout << mapped.at(0) << ' ' << mapped.at(1) << '\n';
}

// @spatial
// @initcheck
