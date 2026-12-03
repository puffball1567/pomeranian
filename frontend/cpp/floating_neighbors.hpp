#pragma once
#include "syntax.hpp"
#include <string>

namespace source_frontend {
std::string floating_neighbor_operation(const std::string& name);
void check_floating_neighbor(Expression& expression);
}
