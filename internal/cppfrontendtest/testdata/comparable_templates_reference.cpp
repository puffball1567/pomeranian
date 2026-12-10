// @koichiro
#include <array>
#include <cstdint>
#include <iostream>
#include <string>

struct Row {
  std::string text;
  bool operator==(const Row&) const = default;
};

struct Complex {
  float real;
  float imaginary;
  bool operator==(const Complex&) const = default;
};

int main() {
  const std::array<std::int64_t, 0> empty{};
  const std::array left{Row{"alpha-01234567890123456789"}, Row{"beta-01234567890123456789"}};
  auto right = left;
  right.at(1).text = "gamma-01234567890123456789";
  const Complex a{1, -2};
  const Complex b{1, 2};
  std::cout << std::boolalpha << (empty == empty) << ' ' << (left == left) << ' ' << (left == right) << '\n'
            << (a == a) << ' ' << (a == b) << ' ' << left.at(1).text << ' ' << right.at(1).text << '\n';
}
