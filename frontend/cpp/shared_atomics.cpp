// @koichiro file
// @spatial file
// @initcheck file
#include "shared_atomics.hpp"
#include "atomic_operations.hpp"
#include <stdexcept>

namespace source_frontend {
std::string shared_atomic_type(const std::string& element) {
  if (!atomic_payload(element)) throw std::runtime_error("Atomic requires a fixed-width integer or boolean payload");
  return "atomic:" + element;
}

std::string shared_atomic_element(const std::string& type) {
  return type.rfind("atomic:", 0) == 0 ? type.substr(7) : "";
}
}
