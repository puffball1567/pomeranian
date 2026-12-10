// @koichiro file
// @spatial file
// @initcheck file
#include <cstdint>
#include <iostream>

extern "C" std::uint64_t source_fn_1() noexcept;
extern "C" std::uint64_t referenceAlignment() noexcept;

int main() {
  const auto actual = source_fn_1();
  const auto expected = referenceAlignment();
  if (actual != expected || expected != 42) return 1;
  std::cout << actual << '\n';
}
