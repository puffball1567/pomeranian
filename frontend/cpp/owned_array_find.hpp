#pragma once
#include "syntax.hpp"

namespace source_frontend {
bool owned_array_find_operation(const std::string& kind);
bool owned_array_find_fallback(const std::string& kind);
void check_owned_array_find_result(Expression& value, const std::string& payload);
}
