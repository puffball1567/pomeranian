#pragma once
#include "syntax.hpp"

namespace source_frontend {
void check_numeric_conversion(Expression& expression);
bool lower_numeric_update_unit(Expression& expression, const std::string& expected);
}
