#pragma once
#include "syntax.hpp"
namespace source_frontend {
bool starts_record_write(const std::vector<Token>& tokens, std::size_t position);
void check_value_update(const Statement& statement, const std::string& element);
Statement lower_value_logical(Statement update, std::size_t ordinal);
}
