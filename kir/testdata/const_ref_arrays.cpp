// @koichiro
#include "const_ref_arrays.hpp"
#include "void_calls.hpp"
namespace const_ref_arrays {
nested_arrays::Matrix change(const nested_arrays::Matrix& input,
                            const std::uint32_t& bias) noexcept {
  void_calls::mark(2);
  auto result = input;
  result[0][1] += bias;
  result[1][2] ^= bias;
  return result;
}
}
