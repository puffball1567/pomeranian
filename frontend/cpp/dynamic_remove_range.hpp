#pragma once
#include "syntax.hpp"

namespace source_frontend {
bool dynamic_remove_range_operation(const std::string& kind);
std::string dynamic_remove_range_context(const Expression& value, const std::string& expected);
void check_dynamic_remove_range(Expression& value);
}
