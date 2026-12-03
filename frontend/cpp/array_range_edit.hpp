#pragma once
#include "syntax.hpp"

namespace source_frontend {
bool array_range_edit_operation(const std::string& kind);
std::string array_range_edit_context(const Expression& value, std::size_t operand,
                                     const std::string& expected);
void check_array_range_edit(Expression& value);
}
