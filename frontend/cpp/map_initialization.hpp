#pragma once
#include "syntax.hpp"

namespace source_frontend {
std::string map_constructor_context(const Expression& value);
bool lower_map_constructor(Expression& value);
}
