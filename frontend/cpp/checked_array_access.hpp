#pragma once
#include "syntax.hpp"

namespace source_frontend {
bool lower_checked_array_access(Expression& value);
std::string checked_array_access_context(const Expression& value, const std::string& expected);
}
