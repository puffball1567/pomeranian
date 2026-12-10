// @koichiro file
// @spatial file
// @initcheck file
#include <cstdint>
#include <iostream>
#include <memory>

static std::int64_t measure(std::int64_t limit, bool early) {
  std::int64_t index = 0;
  std::int64_t total = 0;
  while (index < limit) {
    const auto value = std::make_unique<std::int64_t>(20 + index);
    if (early) return *value;
    total += *value;
    ++index;
  }
  return index == limit ? total : -1;
}

static std::int64_t single(std::int64_t limit) {
  std::int64_t value = 0;
  while (value < limit) ++value;
  return value;
}

int main() {
  const auto result = measure(0, true) == 0 && measure(3, true) == 20
    ? measure(2, false) + single(1) : 0;
  std::cout << result << '\n';
}
