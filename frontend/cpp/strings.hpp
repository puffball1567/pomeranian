#pragma once
#include "syntax.hpp"

namespace source_frontend {
std::string string_literal_hex(const std::string& token, bool template_text = false);
std::string string_literal_value(const std::string& token);
void check_string_operation(Expression& value);
bool functions_use_strings(const std::vector<Function>& functions);
}
