// @koichiro file
// @spatial file
// @initcheck file
#include <cstdint>
#include <iostream>

extern "C" std::uint64_t source_fn_2() noexcept;
extern "C" std::uint64_t referenceStruct() noexcept;

int main() {
  const auto actual = source_fn_2();
  const auto expected = referenceStruct();
  if (actual != expected || expected != 58) return 1;
  std::cout << actual << '\n';
}
