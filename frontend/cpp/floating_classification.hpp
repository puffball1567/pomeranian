#pragma once
#include "syntax.hpp"
#include <string>

namespace source_frontend {
std::string floating_classification_operation(const std::string& name);
void check_floating_classification(Expression& expression);
}
