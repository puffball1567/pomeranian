#pragma once
#include "syntax.hpp"

namespace source_frontend {
bool constant_floating_builtin(const std::string& name);
bool constant_floating_operation(const Expression& value);
bool constant_floating_math_kind(const std::string& kind);
Expression fold_floating_constant(const Expression& value);
Expression fold_floating_math_constant(const Expression& value);
bool equal_floating_constants(const Expression& left, const Expression& right);
}
