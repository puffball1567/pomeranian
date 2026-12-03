#pragma once
#include "syntax.hpp"

namespace source_frontend {
bool owned_array_comparison_operation(const std::string& kind);
void check_owned_array_comparison(Expression& value);
bool lower_owned_array_comparison(Expression& value);
}
