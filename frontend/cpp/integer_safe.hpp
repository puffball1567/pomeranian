#pragma once
#include "syntax.hpp"

namespace source_frontend {
std::string integer_safe_operation(const std::string& name);
void check_integer_safe(Expression& value);
}
