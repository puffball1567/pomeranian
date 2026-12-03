#pragma once
#include "syntax.hpp"

namespace source_frontend {
// Resolve a common numeric type after nonliteral operands have been checked.
void check_minmax(Expression& expression, const std::string& expected);
}
