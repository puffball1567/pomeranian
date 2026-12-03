#pragma once
#include "syntax.hpp"

namespace source_frontend {
bool owned_array_value_access_operation(const std::string& kind);
void check_owned_array_value_access(Expression& value);
bool lower_owned_array_value_access(Expression& value);
}
