#include <cstdint>
#include <cstdio>
#include <memory>
#include <string>

static constexpr auto sample = "This owner is released even when the function exits early.";

static std::int64_t finish(std::unique_ptr<std::string> left, std::int64_t mode,
                           std::unique_ptr<std::int64_t> right) {
  if (mode == 0) return *right;
  return *left == sample ? *right + 1 : 0;
}

static void fail(std::unique_ptr<std::int64_t> owner) {
  throw *owner;
}

int main() {
  const auto early = finish(std::make_unique<std::string>(sample), 0, std::make_unique<std::int64_t>(13));
  std::int64_t failed = 0;
  try {
    fail(std::make_unique<std::int64_t>(14));
  } catch (std::int64_t code) {
    failed = code;
  }
  const auto normal = finish(std::make_unique<std::string>(sample), 2, std::make_unique<std::int64_t>(14));
  return std::printf("%lld\n", static_cast<long long>(early + failed + normal)) < 0 ? 1 : 0;
}

// @koichiro
// @spatial
// @initcheck
