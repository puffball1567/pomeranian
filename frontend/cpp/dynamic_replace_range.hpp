#pragma once
#include "syntax.hpp"

namespace source_frontend {
bool dynamic_replace_range_operation(const std::string& kind);
std::string dynamic_replace_range_context(const Expression& value, std::size_t index,
                                          const std::string& expected);
void check_dynamic_replace_range(Expression& value);
}
