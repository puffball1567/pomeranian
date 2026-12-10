#include <cstdint>
#include <cstdio>
#include <memory>
#include <string>

#if !defined(POME_BOX_READY) || !defined(POME_BOX_ABI) || POME_BOX_ABI != 7
#error Unexpected Box profile for this fixture
#endif

static auto forward(std::unique_ptr<std::string> owner) {
  return owner;
}

int main() {
  const auto owner = forward(std::make_unique<std::string>("The selected Box contract carries this owned payload."));
  const std::int64_t result = *owner == "The selected Box contract carries this owned payload." ? 42 : 0;
  return std::printf("%lld\n", static_cast<long long>(result)) < 0 ? 1 : 0;
}

// @koichiro
// @spatial
// @initcheck
