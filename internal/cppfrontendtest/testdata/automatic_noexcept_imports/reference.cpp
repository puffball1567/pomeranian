// @koichiro file
// @spatial file
// @initcheck file
#define POME_NATIVE_NOTHROW 1
#include "api.hpp"
#include <iostream>

int main() {
  std::cout << packet::addBias(2) + packet::doubleValue(10) << '\n';
}
