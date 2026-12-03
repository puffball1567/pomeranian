#pragma once
#include "syntax.hpp"

namespace source_frontend {
bool checked_arithmetic_name(const std::string& name);
bool saturating_arithmetic_name(const std::string& name);
void check_checked_arithmetic(Expression& expression);
void check_saturating_arithmetic(Expression& expression);
}
