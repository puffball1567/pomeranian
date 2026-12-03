#pragma once
#include "syntax.hpp"

namespace source_frontend {
std::string reference_element(const std::string& type);
std::string reference_type(const std::string& element);
void check_reference(Expression& value);
}
