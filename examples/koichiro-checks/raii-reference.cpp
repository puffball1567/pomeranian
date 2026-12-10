#include <cstdint>
#include <cstdio>
#include <memory>
#include <string>
#include <utility>

static std::int64_t consume(std::unique_ptr<std::string> owner) {
  auto saved = std::move(owner);
  return *saved == "Keep this long string alive through the owning move." ? 41 : 0;
}

int main() {
  std::int64_t total = 0;
  {
    const auto local = std::make_unique<std::int64_t>(1);
    total = *local;
  }
  total += consume(std::make_unique<std::string>("Keep this long string alive through the owning move."));
  return std::printf("%lld\n", static_cast<long long>(total)) < 0 ? 1 : 0;
}

// @koichiro
// @spatial
// @initcheck
