// @koichiro
#include "class_field_access.hpp"
#include "classes.hpp"
#include <stdexcept>

namespace source_frontend {
void check_class_field_write(const std::string& receiver, const std::string& field,
                             const checking::Signatures& signatures) {
  if (!class_type_name(receiver)) return;
  for (const auto& [name, signature] : signatures) {
    if (signature.result == receiver && signature.class_readonly_fields.count(field))
      throw std::runtime_error("write through readonly class field: " + field);
  }
}
}

// @spatial
// @initcheck
