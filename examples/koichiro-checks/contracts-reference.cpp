// @koichiro
#include <cstdint>
#include <cstdio>

namespace {

struct SourceError {
  std::int64_t code;
};

std::int64_t status(std::int64_t value = 21) noexcept {
  const std::int64_t clamped = value < 2 ? 2 : value;
  return clamped * 2;
}

void signal(std::int64_t code) {
  throw SourceError{code};
}

std::int64_t result() noexcept {
  try {
    signal(status());
    return 0;
  } catch (const SourceError& error) {
    return status(0) == 4 ? error.code : 0;
  }
}

}

int main() {
  return std::printf("%lld\n", static_cast<long long>(result())) < 0 ? 1 : 0;
}

// @spatial
// @initcheck
// @koichiro
