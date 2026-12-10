// @koichiro file
// @spatial file
// @initcheck file
#include "api.hpp"
#include <iostream>

int main() {
  const auto result = vendor::enabled(false) ? 0 : vendor::mix(10, 11) + vendor::math::delta(6);
  std::cout << result << '\n';
}
