// @koichiro file
// @spatial file
// @initcheck file
#include <cstdint>
#include <cstdlib>
#include <iostream>
#include <memory>

static std::int64_t checked(std::int64_t input) {
  const auto owner = std::make_unique<std::int64_t>(input);
  if (input < 0 || input > 100 || *owner != input) std::abort();
  return *owner + 2;
}

int main() {
  const auto answer = checked(0) + checked(38);
  if (answer != 42) std::abort();
  std::cout << answer << '\n';
}
