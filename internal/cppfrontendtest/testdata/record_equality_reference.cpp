// @koichiro
#include <array>
#include <cstdint>
#include <iostream>
#include <string>

struct Text {
  std::string value;
  bool operator==(const Text&) const = default;
};

struct Rows {
  std::array<Text, 2> value;
  bool operator==(const Rows&) const = default;
};

std::int64_t increment(std::int64_t value) { return value + 1; }

int main() {
  const Rows left{{Text{"alpha-01234567890123456789"}, Text{"beta-01234567890123456789"}}};
  auto changed = left;
  changed.value.at(1).value = "gamma-01234567890123456789";
  const std::array<std::int64_t, 0> empty{};
  const auto saved = &increment;
  const std::int64_t first = 42;
  const std::int64_t second = 41;

  std::cout << std::boolalpha << (left == left) << ' ' << (left == changed) << ' '
            << left.value.at(1).value << ' ' << changed.value.at(1).value << '\n'
            << (empty == empty) << ' ' << (first == second) << ' ' << saved(41) << '\n';
}
