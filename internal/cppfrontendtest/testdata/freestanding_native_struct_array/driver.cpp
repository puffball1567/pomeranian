// @koichiro file
// @spatial file
// @initcheck file
#include <cstdint>
#include <iostream>

extern "C" std::uint64_t source_fn_2() noexcept;
extern "C" std::uint64_t referenceArray() noexcept;

int main() {
  const auto actual = source_fn_2();
  const auto expected = referenceArray();
  if (actual != expected || expected != 70) return 1;
  std::cout << actual << '\n';
}
