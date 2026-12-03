#pragma once
#include "syntax.hpp"

namespace source_frontend {
std::string integer_alignment_operation(const std::string& name);
void check_integer_alignment(Expression& value);
}
