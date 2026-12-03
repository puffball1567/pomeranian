#include "nested_arrays.hpp"
#include "void_calls.hpp"
namespace nested_arrays {
Matrix make(std::uint32_t seed) noexcept {
  void_calls::mark(1);
  return {{{seed, seed + 1, seed + 2}, {seed + 3, seed + 4, seed + 5}}};
}
Matrix change(Matrix value, std::uint32_t bias) noexcept {
  void_calls::mark(2);
  value[0][1] += bias;
  value[1][2] ^= bias;
  return value;
}
}
