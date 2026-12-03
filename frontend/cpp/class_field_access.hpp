#pragma once
#include "checking.hpp"

namespace source_frontend {
// Reject writes through a nominal readonly field before selecting its type.
// Detached owning copies retain ordinary mutability; constructor lowering
// initializes its own fields through private locals instead of these paths.
void check_class_field_write(const std::string& receiver, const std::string& field,
                             const checking::Signatures& signatures);
}
