#include <cstdint>
#include <cstdio>
#include <memory>
#include <string>
#include <utility>

static std::int64_t transfer(std::unique_ptr<std::int64_t> owner) {
  auto saved = std::move(owner);
  auto destination = std::make_unique<std::int64_t>(-1);
  destination = std::move(saved);
  return *destination + 2;
}

int main() {
  auto text = std::make_unique<std::string>("Move this string with independently allocated storage.");
  auto destination = std::make_unique<std::string>("Replace this string and release its old storage.");
  destination = std::move(text);
  const auto result = *destination == "Move this string with independently allocated storage."
                          ? transfer(std::make_unique<std::int64_t>(40))
                          : 0;
  return std::printf("%lld\n", static_cast<long long>(result)) < 0 ? 1 : 0;
}

// @koichiro
// @spatial
// @initcheck
