#pragma once
#include "syntax.hpp"

namespace source_frontend {
bool floating_math_name(const std::string& name);
void check_floating_math(Expression& expression);
}
