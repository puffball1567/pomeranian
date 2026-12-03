#pragma once
#include "syntax.hpp"
#include <string>

namespace source_frontend {
bool complex_type(const std::string& type);
std::string complex_component(const std::string& type);
void check_complex_operation(Expression& expression);
}
