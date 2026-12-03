#pragma once
#include "syntax.hpp"

namespace source_frontend {
// Structural value interfaces lower to checked records of data and callables.
// Source positions are retained; runtime dispatch uses the stored callable.
std::vector<Token> expand_value_interfaces(const std::vector<Token>& tokens);
}
