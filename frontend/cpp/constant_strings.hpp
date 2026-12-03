#pragma once
#include "syntax.hpp"

namespace source_frontend {
bool constant_string_builtin(const std::string& name);
Expression fold_string_constant(const Expression& expression);
}
