#pragma once
#include "syntax.hpp"

namespace source_frontend {
bool dynamic_insert_operation(const std::string& kind);
std::string dynamic_insert_context(const Expression& value, std::size_t index,
                                   const std::string& expected);
void check_dynamic_insert(Expression& value);
}
