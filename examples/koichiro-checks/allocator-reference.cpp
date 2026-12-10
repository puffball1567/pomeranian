#include <cstdint>
#include <cstdio>
#include <memory>
#include <string>
#include <utility>

static std::int64_t score(std::unique_ptr<std::string> owner) {
  return *owner == "The Box owns this allocation until the end of score." ? 20 : 0;
}

int main() {
  auto text = std::make_unique<std::string>("The Box owns this allocation until the end of score.");
  auto count = std::make_unique<std::int64_t>(0);
  const auto step = std::make_unique<std::int64_t>(1);
  count = std::make_unique<std::int64_t>(21);
  const auto value = score(std::move(text)) + *count + *step;
  return std::printf("%lld\n", static_cast<long long>(value)) < 0 ? 1 : 0;
}

// @koichiro
// @spatial
// @initcheck
