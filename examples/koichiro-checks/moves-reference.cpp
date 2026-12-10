#include <cstdint>
#include <cstdio>
#include <memory>
#include <utility>

static std::int64_t consume(std::unique_ptr<std::int64_t> left, std::int64_t bias,
                            std::unique_ptr<std::int64_t> right) noexcept {
  return *left + bias + *right;
}

static std::int64_t forward(std::unique_ptr<std::int64_t> first,
                            std::unique_ptr<std::int64_t> second) noexcept {
  return consume(std::move(first), 1, std::move(second));
}

int main() {
  auto first = std::make_unique<std::int64_t>(19);
  auto second = std::make_unique<std::int64_t>(22);
  const auto result = forward(std::move(first), std::move(second));
  return std::printf("%lld\n", static_cast<long long>(result)) < 0 ? 1 : 0;
}

// @koichiro
// @spatial
// @initcheck
