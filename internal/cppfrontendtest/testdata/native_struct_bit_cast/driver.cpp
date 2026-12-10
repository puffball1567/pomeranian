// @koichiro file
// @spatial file
// @initcheck file
#include <cstdint>
#include <iostream>

extern "C" std::uint64_t source_fn_0() noexcept;
extern "C" std::uint64_t referenceBitCast() noexcept;

int main() {
  const auto actual = source_fn_0();
  const auto expected = referenceBitCast();
  if (expected == 0 || actual != expected) return 1;
  std::cout << actual << '\n';
}
