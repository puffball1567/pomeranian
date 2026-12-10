#include <cstdint>
#include <cstdio>
#include <memory>
#include <string>
#include <utility>

static auto seed(std::int64_t value) {
  return std::make_unique<std::int64_t>(value);
}

static auto combine(std::unique_ptr<std::string> left, std::int64_t bias,
                    std::unique_ptr<std::int64_t> right) {
  const auto adjustment = *left == "Keep the string owned until combine returns." ? bias : 0;
  return std::make_unique<std::int64_t>(*right + adjustment);
}

static auto consume(std::unique_ptr<std::int64_t> owner) {
  return *owner;
}

int main() {
  auto left = std::make_unique<std::string>("Keep the string owned until combine returns.");
  auto right = seed(22);
  auto combined = combine(std::move(left), 20, std::move(right));
  return std::printf("%lld\n", static_cast<long long>(consume(std::move(combined)))) < 0 ? 1 : 0;
}

// @koichiro
// @spatial
// @initcheck
