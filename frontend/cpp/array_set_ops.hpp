#pragma once
#include "syntax.hpp"

namespace source_frontend {
bool array_set_operation(const std::string& kind);
std::string array_set_context(const Expression& value, std::size_t index, const std::string& expected);
void check_array_set_operation(Expression& value);
}
