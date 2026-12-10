#include <cstdint>
#include <cstdio>
#include <memory>
#include <string>

int main() {
  std::int64_t total = 0;
  {
    const auto count = std::make_unique<std::int64_t>(1);
    auto message = std::make_unique<std::string>("This text moves into a Box and is released at block exit.");
    const auto copy = std::make_unique<std::string>(*message);
    message = std::make_unique<std::string>("replacement");
    total = *count + (*copy == "This text moves into a Box and is released at block exit." ? 41 : 0);
  }
  return std::printf("%lld\n", static_cast<long long>(total)) < 0 ? 1 : 0;
}

// @koichiro
// @spatial
// @initcheck
