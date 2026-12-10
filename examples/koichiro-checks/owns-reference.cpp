#include <cstdint>
#include <cstdio>
#include <memory>

static std::unique_ptr<std::int64_t> make_owner(std::int64_t value, bool direct) {
  return std::make_unique<std::int64_t>(direct ? value : value + 2);
}

static std::unique_ptr<std::int64_t> forward(std::unique_ptr<std::int64_t> owner) {
  return owner;
}

int main() {
  const auto left = make_owner(20, true);
  const auto right = forward(make_owner(20, false));
  return std::printf("%lld\n", static_cast<long long>(*left + *right)) < 0 ? 1 : 0;
}

// @koichiro
// @spatial
// @initcheck
