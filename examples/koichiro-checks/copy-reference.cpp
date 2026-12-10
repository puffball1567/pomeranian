#include <cstdint>
#include <cstdio>
#include <memory>
#include <string>

static std::unique_ptr<std::int64_t> make_owner(std::int64_t& counter) {
  ++counter;
  return std::make_unique<std::int64_t>(42);
}

int main() {
  auto original = std::make_unique<std::int64_t>(40);
  auto duplicate = std::make_unique<std::int64_t>(*original);
  *duplicate = 42;
  *original = 41;

  const auto text = std::make_unique<std::string>("A long original string with independent storage.");
  {
    auto other_text = std::make_unique<std::string>(*text);
    *other_text = "A separate string stored only in the duplicate.";
  }

  auto counter = std::make_unique<std::int64_t>(0);
  const auto from_temporary = std::make_unique<std::int64_t>(*make_owner(*counter));
  const auto result = *original == 41 && *duplicate == 42 &&
      *text == "A long original string with independent storage." &&
      *counter == 1 ? *from_temporary : 0;
  return std::printf("%lld\n", static_cast<long long>(result)) < 0 ? 1 : 0;
}

// @koichiro
// @spatial
// @initcheck
