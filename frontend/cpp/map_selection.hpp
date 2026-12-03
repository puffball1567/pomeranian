#pragma once
#include "syntax.hpp"

namespace source_frontend {
bool map_selection_operation(const std::string& kind);
std::string map_selection_key_context(const Expression& value);
void check_map_selection(Expression& value);
}
