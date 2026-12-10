// @koichiro file
// @spatial file
// @initcheck file
#include <cstdint>
#include <iostream>

extern "C" std::uint64_t source_fn_0() noexcept;
extern "C" std::int64_t referenceLayout(std::int64_t query) noexcept;

int main() {
  auto measurements = source_fn_0();
  for (std::int64_t query = 0; query < 6; ++query) {
    const auto actual = static_cast<std::int64_t>(measurements & 0xff);
    if (actual != referenceLayout(query)) return 1;
    std::cout << actual << '\n';
    measurements >>= 8;
  }
  return measurements == 0 ? 0 : 1;
}
