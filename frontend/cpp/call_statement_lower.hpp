#pragma once
#include "syntax.hpp"

namespace source_frontend {
Statement lower_call_statement(Expression value, unsigned depth = 0);
bool call_statement_continuation(const std::string& token);
bool indexed_call_statement(const std::vector<Token>& tokens, std::size_t position);
}
