#include <iostream>

int main() {
  std::cout << "prompt> " << std::flush;
  if (!std::cout) {
    std::cerr << "stdout flush failed\n";
    return 0;
  }
  std::cout << "こんにちは\n";
  std::cerr << "note\n" << std::flush;
}

// @kenbi
// @spatial
// @initcheck
