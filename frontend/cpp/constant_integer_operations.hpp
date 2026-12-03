#pragma once
#include "syntax.hpp"

namespace source_frontend {
bool constant_integer_operation_builtin(const std::string& name);
bool constant_integer_operation_kind(const std::string& kind);
Expression fold_integer_operation_constant(const Expression& expression);
}
