#pragma once
#include "syntax.hpp"
#include <string>

namespace source_frontend {
struct ValueOperator { std::string text; std::size_t tokens = 1; };
ValueOperator value_operator(const std::vector<Token>& tokens, std::size_t position);
int binary_precedence(const std::string& op);
bool integer_binary(const std::string& op);
bool compound_assignment(const std::string& op);
}
