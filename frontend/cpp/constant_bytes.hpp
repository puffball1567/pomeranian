#pragma once
#include "syntax.hpp"

namespace source_frontend {
bool constant_byte_builtin(const std::string& name);
bool constant_byte_kind(const std::string& kind);
Expression fold_byte_constant(const Expression& expression);
}
