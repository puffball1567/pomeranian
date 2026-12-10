#include <cstdint>
#include <cstdio>
#include <string>
#include <utility>

static constexpr auto sample = "Each indirect call keeps an independent string value.";
using Score = std::int64_t (*)(std::string) noexcept;

static std::int64_t first(std::string text) noexcept {
  return text == sample ? 20 : 0;
}

static std::int64_t second(std::string text) noexcept {
  return text == sample ? 22 : 0;
}

static std::int64_t select(bool useSecond, std::string text) noexcept {
  Score score = first;
  if (useSecond) score = second;
  return score(std::move(text));
}

int main() {
  const std::string text = sample;
  const auto a = select(false, text);
  const auto b = select(true, text);
  return std::printf("%lld\n", static_cast<long long>(a + b)) < 0 ? 1 : 0;
}

// @koichiro
// @spatial
// @initcheck
