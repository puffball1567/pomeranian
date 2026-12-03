#pragma once
#include "syntax.hpp"

namespace source_frontend {
bool dynamic_extract_operation(const std::string& kind);
std::string dynamic_extract_context(const std::string& expected);
bool check_dynamic_extract(Expression& value);
}
