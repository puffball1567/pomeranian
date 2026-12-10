// @koichiro file
// @spatial file
// @initcheck file
#include <cstdint>
#include <iostream>
#include <memory>
#include <string>

static std::unique_ptr<std::int64_t> makeScore(std::int64_t value) {
  return std::make_unique<std::int64_t>(value);
}

int main() {
  const auto first = makeScore(19);
  std::int64_t extra = 0;
  {
    const auto label = std::make_unique<std::string>("a label with an independently allocated string payload");
    if (*label != "a label with an independently allocated string payload") {
      std::cout << 0 << '\n';
      return 0;
    }
    const auto nested = std::make_unique<std::int64_t>(2);
    extra = *nested;
  }
  const auto last = std::make_unique<std::int64_t>(21);
  std::cout << *first + *last + extra << '\n';
}
